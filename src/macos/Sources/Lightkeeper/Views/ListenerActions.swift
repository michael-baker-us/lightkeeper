import SwiftUI

// The process may have opened its socket after it started.
struct ProcessUptime: View {
  @EnvironmentObject private var store: Store
  let target: Target

  static func label(_ interval: TimeInterval) -> String {
    let seconds = max(0, Int(interval))
    let minutes = seconds / 60
    let hours = minutes / 60
    let days = hours / 24
    if days > 0 { return "\(days)d" + (hours % 24 == 0 || days >= 100 ? "" : " \(hours % 24)h") }
    if hours > 0 { return "\(hours)h" + (minutes % 60 == 0 ? "" : " \(minutes % 60)m") }
    return minutes > 0 ? "\(minutes)m" : "\(seconds)s"
  }

  var body: some View {
    if let start = target.startedAt {
      let uptime = Self.label(store.now.timeIntervalSince(start))
      Text("Up \(uptime)").font(Panel.caption).monospacedDigit().foregroundStyle(Color.detail)
        .fixedSize().accessibilityLabel("Process uptime \(uptime)")
        .help("Process started " + start.formatted(date: .abbreviated, time: .standard))
    }
  }
}

struct ListenerName: View {
  let row: Listener
  let showPID: Bool

  var body: some View {
    HStack(spacing: 4) {
      Text(showPID ? "PID \(row.target.pid)" : row.target.owner)
        .font(Panel.heading).monospacedDigit().help(row.target.owner)
      if row.networkBound {
        Image(systemName: "network").font(Panel.caption).foregroundStyle(Color.detail)
          .fixedSize().accessibilityLabel("May be reachable from the network")
          .help("May be reachable from the network. Firewall rules still apply.")
      }
      ProcessUptime(target: row.target)
    }
  }
}

extension Listener {
  var canPin: Bool {
    target.projectRoot != nil || (target.cwd != nil && target.executable != nil)
  }
}

struct ListenerActions: View {
  @EnvironmentObject private var store: Store
  let row: Listener

  var body: some View {
    if row.canPin {
      Button(row.pinned ? "Unpin" : "Pin") { store.togglePin(row) }
        .disabled(store.loadingPortPins)
      Divider()
    }
    AddressActions(row: row)
    RevealDirectory(target: row.target)
  }
}

struct ProcessScope: View {
  let target: Target

  var body: some View {
    Text("PID " + String(target.pid) + "  ·  " + target.scope)
      .font(Panel.caption.monospaced()).foregroundStyle(Color.detail)
      .fixedSize(horizontal: false, vertical: true)
      .help(target.startedAt.map { "Started " + $0.formatted(date: .abbreviated, time: .standard) } ?? target.scope)
  }
}

struct AddressLinks: View {
  let row: Listener

  var body: some View {
    HStack(spacing: 14) { AddressActions(row: row) }
      .buttonStyle(.link).font(Panel.control)
  }
}

struct AddressActions: View {
  @EnvironmentObject private var store: Store
  let row: Listener

  var body: some View {
    if let url = row.url {
      Button("Open in browser") { NSWorkspace.shared.open(url) }
        .disabled(!store.connected || store.snapshot?.source != "live")
    }
    if let address = row.copyAddress {
      Button(row.url == nil ? "Copy address" : "Copy URL") {
        let board = NSPasteboard.general
        board.clearContents()
        if !board.setString(address, forType: .string) { store.message = "Could not copy address" }
      }.help(address)
    }
  }
}

struct RevealDirectory: View {
  @EnvironmentObject private var store: Store
  let target: Target

  var body: some View {
    if let path = target.path, path.hasPrefix("/"), store.snapshot?.source == "live" {
      Button("Reveal in Finder") {
        var isDirectory: ObjCBool = false
        guard FileManager.default.fileExists(atPath: path, isDirectory: &isDirectory),
          isDirectory.boolValue, FileManager.default.isReadableFile(atPath: path)
        else {
          store.message = "Directory unavailable"
          return
        }
        NSWorkspace.shared.activateFileViewerSelecting([URL(fileURLWithPath: path)])
      }.disabled(!store.connected)
    }
  }
}

struct FolderActions: View {
  @EnvironmentObject private var store: Store
  let path: String

  var body: some View {
    Group {
      Button("Finder") { open(nil) }.help("Show project in Finder")
      Button("Terminal") { open("com.apple.Terminal") }.help("Open Terminal here")
      if NSWorkspace.shared.urlForApplication(withBundleIdentifier: "com.microsoft.VSCode") != nil {
        Button("VS Code") { open("com.microsoft.VSCode") }.help("Open project in Visual Studio Code")
      }
    }.disabled(store.snapshot?.source == "demo")
  }

  private func open(_ bundle: String?) {
    var isDirectory: ObjCBool = false
    guard path.hasPrefix("/"), FileManager.default.fileExists(atPath: path, isDirectory: &isDirectory),
      isDirectory.boolValue else { store.message = "Directory unavailable"; return }
    let url = URL(fileURLWithPath: path, isDirectory: true)
    guard let bundle else { NSWorkspace.shared.activateFileViewerSelecting([url]); return }
    guard let app = NSWorkspace.shared.urlForApplication(withBundleIdentifier: bundle) else {
      store.message = "Application unavailable"
      return
    }
    NSWorkspace.shared.open([url], withApplicationAt: app, configuration: .init()) { _, error in
      if let error { DispatchQueue.main.async { store.message = error.localizedDescription } }
    }
  }
}
