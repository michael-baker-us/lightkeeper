import Darwin
import Foundation

struct Failure: Error, Decodable, LocalizedError {
  let message: String
  var errorDescription: String? { message }
  static let offline = Failure(message: "Service unavailable. Check Lightkeeper and reconnect.")
}
private struct Reply<R: Decodable>: Decodable {
  let v: Int
  let id: String?
  let event: String?
  let ok: Bool
  let error: Failure?
  let result: R?
}
struct Receipt: Decodable { let revision: Int64 }

// Each subscription has a single blocking reader on a utility queue.
// Cancellation shuts down only its own descriptor and wakes recv.
final class Socket: @unchecked Sendable {
  private let lock = NSLock()
  private var fd: Int32 = -1
  private var cancelled = false
  private var bytes = Data()
  private static let limit = 1 << 20
  init() {}
  func cancel() {
    lock.withLock {
      cancelled = true
      if fd >= 0 { shutdown(fd, SHUT_RDWR) }
    }
  }
  func close() {
    lock.withLock {
      if fd >= 0 {
        Darwin.close(fd)
        fd = -1
      }
    }
  }
  deinit { close() }
  func open(_ request: Request) throws {
    let env = ProcessInfo.processInfo.environment
    let dir = [env["LIGHTKEEPER_HOME"], env["PORTSIDE_HOME"]].compactMap { $0 }
      .first { !$0.isEmpty } ?? NSHomeDirectory() + "/.portside"
    let path = dir + "/portside.sock"
    for (name, mode) in [(dir, 0o40700), (path, 0o140600)] {
      var st = stat()
      guard lstat(name, &st) == 0, st.st_uid == geteuid(), Int(st.st_mode) == mode else {
        throw Failure.offline
      }
    }
    var addr = sockaddr_un()
    addr.sun_family = sa_family_t(AF_UNIX)
    let name = Array(path.utf8) + [UInt8(0)]
    guard name.count <= MemoryLayout.size(ofValue: addr.sun_path) else { throw Failure.offline }
    withUnsafeMutableBytes(of: &addr.sun_path) { buf in buf.copyBytes(from: name) }
    let sock = socket(AF_UNIX, SOCK_STREAM, 0)
    guard sock >= 0 else { throw Failure.offline }
    try lock.withLock {
      if cancelled {
        Darwin.close(sock)
        throw Failure.offline
      }
      fd = sock
    }
    var flag: Int32 = 1
    setsockopt(sock, SOL_SOCKET, SO_NOSIGPIPE, &flag, socklen_t(MemoryLayout.size(ofValue: flag)))
    var timeout = timeval(tv_sec: request.op == "subscribe" ? 45 : 9, tv_usec: 0)
    for opt in [SO_RCVTIMEO, SO_SNDTIMEO] {
      setsockopt(sock, SOL_SOCKET, opt, &timeout, socklen_t(MemoryLayout.size(ofValue: timeout)))
    }
    let connected = withUnsafePointer(to: &addr) { p in
      p.withMemoryRebound(to: sockaddr.self, capacity: 1) {
        Darwin.connect(sock, $0, socklen_t(MemoryLayout<sockaddr_un>.size))
      }
    }
    var uid: uid_t = 0
    var gid: gid_t = 0
    guard connected == 0, getpeereid(sock, &uid, &gid) == 0, uid == geteuid() else {
      throw Failure.offline
    }
    var data = try JSONEncoder().encode(request)
    data.append(10)
    try data.withUnsafeBytes { p in
      var offset = 0
      while offset < data.count {
        let n = send(sock, p.baseAddress!.advanced(by: offset), data.count - offset, 0)
        guard n > 0 else { throw Failure.offline }
        offset += n
      }
    }
  }
  func read<R: Decodable>(_ type: R.Type, id: String?) throws -> R {
    var chunk = [UInt8](repeating: 0, count: 8192)
    while true {
      if let i = bytes.firstIndex(of: 10) {
        guard i - bytes.startIndex < Self.limit else { throw Failure.offline }
        let line = bytes.prefix(upTo: i)
        let reply = try Snapshot.decoder().decode(Reply<R>.self, from: line)
        bytes.removeSubrange(...i)
        guard reply.v == 1, reply.id == id, id != nil || reply.event == "snapshot" else {
          throw Failure.offline
        }
        if let failure = reply.error { throw failure }
        guard reply.ok, let value = reply.result else { throw Failure.offline }
        return value
      }
      guard bytes.count < Self.limit else { throw Failure.offline }
      let n = recv(fd, &chunk, chunk.count, 0)
      guard n > 0 else { throw Failure.offline }
      bytes.append(contentsOf: chunk.prefix(n))
    }
  }
}
