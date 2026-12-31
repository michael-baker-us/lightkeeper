import SwiftUI

struct ListenerName: View {
  let row: Listener

  var body: some View {
    HStack(spacing: 4) {
      Text(row.target.owner).font(Panel.heading).help(row.target.owner)
      if row.networkBound {
        Image(systemName: "network").font(Panel.caption).foregroundStyle(Color.detail)
          .fixedSize().accessibilityLabel("May be reachable from the network")
          .help("May be reachable from the network. Firewall rules still apply.")
      }
    }
  }
}

struct ListenerActions: View {
  let row: Listener

  var body: some View {
    AddressActions(row: row)
    RevealDirectory(target: row.target)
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
