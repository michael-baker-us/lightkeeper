import Foundation
import Network

struct Endpoint: Decodable {
  let address: String
  let port: Int
  // Discovery sends numeric addresses. A bind says nothing about firewall rules.
  var networkBound: Bool {
    if let ip = IPv4Address(address) { return ip.rawValue.first != 127 }
    guard let ip = IPv6Address(address) else { return false }
    if ip.isIPv4Mapped, let v4 = ip.asIPv4 { return v4.rawValue.first != 127 }
    return !ip.isLoopback
  }
  var label: String { address.contains(":") ? "[\(address)]:\(port)" : "\(address):\(port)" }
}
enum Mode: String, Codable, CaseIterable {
  case none, lease, curfew
  var label: String {
    switch self {
    case .none: return "No limit"
    case .lease: return "Lease"
    case .curfew: return "Curfew"
    }
  }
  var symbol: String {
    switch self {
    case .none: return "infinity"
    case .lease: return "timer"
    case .curfew: return "moon.fill"
    }
  }
}
struct Schedule: Decodable {
  var mode: Mode
  var deadline: Date?
  func isDueSoon(_ now: Date) -> Bool {
    guard let deadline else { return false }
    return deadline.timeIntervalSince(now) <= 120
  }
  func caption(_ now: Date) -> String {
    guard let deadline else { return "No limit" }
    let secs = Int(ceil(deadline.timeIntervalSince(now)))
    if secs <= 0 { return "Due" }
    if isDueSoon(now) { return String(format: "%d:%02d left", secs / 60, secs % 60) }
    if mode == .curfew { return deadline.formatted(date: .omitted, time: .shortened) }
    let minutes = (secs + 59) / 60
    return minutes % 60 == 0 ? "\(minutes/60)h left" : "\(minutes)m left"
  }
}
struct Target: Decodable, Identifiable {
  let id: String
  let revision: Int64
  let pid: Int
  let owner: String
  let executable: String?
  let command: String?
  let cwd: String?
  let projectRoot: String?
  let branch: String?
  let startedAt: Date?
  let rssBytes: UInt64?
  let protectedReason: String?
  var applicationID: String?
  let endpoints: [Endpoint]
  let web: Bool?
  let schedule: Schedule
  var path: String? { projectRoot ?? cwd }
  var ports: [Int] { Set(endpoints.map(\.port)).sorted() }
  var scope: String { ports.map { ":\($0)" }.joined(separator: ", ") }
  var memory: String { rssBytes.map { "\($0>>20) MiB" } ?? "—" }
  var reason: String? {
    guard let protectedReason else { return nil }
    return [
      "database": "Database service", "system": "System or reserved service",
      "shared": "Shared or unverified runtime", "foreign": "Owned by another user",
      "identity_unknown": "Identity unavailable",
    ][protectedReason] ?? "Protected service"
  }
  func url(port: Int) -> URL? {
    guard web == true, (1...65535).contains(port),
      let ep = endpoints.first(where: {
        $0.port == port && ["::1", "127.0.0.1", "::", "0.0.0.0"].contains($0.address)
      })
    else { return nil }
    let host = ep.address.contains(":") ? "[::1]" : "127.0.0.1"
    return URL(string: "http://\(host):\(port)/")
  }
}
struct Listener: Identifiable {
  let target: Target
  let port: Int
  var pinned = false
  var id: String { "\(target.id)/\(port)" }
  var networkBound: Bool {
    target.endpoints.contains { $0.port == port && $0.networkBound }
  }
  var url: URL? { target.url(port: port) }
  var copyAddress: String? {
    url?.absoluteString ?? target.endpoints.first { $0.port == port }?.label
  }
  func matches(_ query: String) -> Bool {
    query.isEmpty
      || [
        ":\(port)", String(target.pid), target.owner, target.executable ?? "", target.command ?? "",
        target.branch ?? "", target.projectRoot ?? "",
      ].joined(separator: " ").localizedCaseInsensitiveContains(query)
  }
}
struct StopProgress: Decodable {
  let target, owner, scope: String
}

struct Snapshot: Decodable {
  let schema: Int
  let source: String
  let sequence: UInt64
  let capturedAt: Date
  let partial: Bool
  var targets: [Target]
  let notice: String?
  var stopping: [StopProgress]?
  var rows: [Listener] {
    targets.flatMap { t in t.ports.map { Listener(target: t, port: $0) } }.sorted {
      ($0.port, $0.id) < ($1.port, $1.id)
    }
  }
  var count: Int { Set(targets.flatMap(\.ports)).count }
  var timed: Int { targets.filter { $0.schedule.deadline != nil }.count }
  static func decoder() -> JSONDecoder {
    let decoder = JSONDecoder()
    decoder.dateDecodingStrategy = .custom { d in
      let value = try d.singleValueContainer().decode(String.self)
      if let date = try? Date(value, strategy: .iso8601.time(includingFractionalSeconds: true)) {
        return date
      }
      return try Date(value, strategy: .iso8601)
    }
    return decoder
  }
}
struct Request: Encodable {
  var v = 1
  var id = UUID().uuidString
  let op: String
  var target: String?
  var ifRevision: Int64?
  var durationSeconds: Int?
  var deadline: String?
  var zone: String?
  var visible: Bool?
}
func curfew(now: Date, hour: Int, minute: Int, zone: TimeZone) -> Date? {
  var cal = Calendar(identifier: .gregorian)
  cal.timeZone = zone
  let today = cal.startOfDay(for: now)
  for delta in 0...1 {
    guard let day = cal.date(byAdding: .day, value: delta, to: today) else { return nil }
    let components = DateComponents(hour: hour, minute: minute, second: 0)
    let candidates: [Date] = [Calendar.RepeatedTimePolicy.first, .last].compactMap { policy in
      guard
        let date = cal.nextDate(
          after: day.addingTimeInterval(-1), matching: components, matchingPolicy: .strict,
          repeatedTimePolicy: policy, direction: .forward), cal.isDate(date, inSameDayAs: day)
      else { return nil }
      return date
    }
    if candidates.isEmpty { return nil }
    if let date = candidates.filter({ $0 > now }).min() { return date }
  }
  return nil
}
