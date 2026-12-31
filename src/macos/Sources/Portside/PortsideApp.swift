import SwiftUI

@main struct PortsideApp: App {
  @StateObject private var store = Store()
  var body: some Scene {
    MenuBarExtra {
      MenuPanel().environmentObject(store)
    } label: {
      HStack(spacing: 3) {
        Image(
          systemName: store.connected && store.snapshot?.partial == false
            ? "circle.lefthalf.filled" : "exclamationmark.circle")
        Text(store.snapshot.map { String($0.count) } ?? "–").monospacedDigit()
      }.accessibilityLabel("Portside, \(store.snapshot?.count ?? 0) listening ports")
    }.menuBarExtraStyle(.window)
    Window("Portside", id: "desktop") {
      Desktop().environmentObject(store).frame(minWidth: 490, minHeight: 420)
    }.defaultSize(width: 1000, height: 640).windowResizability(.contentMinSize)
    Settings {
      VStack(alignment: .leading, spacing: 14) {
        Label("Portside", systemImage: "circle.lefthalf.filled").font(.title2.bold())
        Text(
          "Portside uses a local service to monitor TCP listeners. Closing this app leaves committed deadlines in place. Use No limit to release a schedule."
        )
        Text("If the service is offline, deadlines cannot be enforced until it reconnects.")
          .foregroundStyle(.secondary)
        Button("Reconnect") { store.connect() }
      }.fixedSize(horizontal: false, vertical: true).padding(24).frame(width: 380)
    }
  }
}
