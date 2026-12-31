import SwiftUI

@main struct LightkeeperApp: App {
  @StateObject private var store = Store()
  private var menuIndicator: (image: NSImage, warning: String) {
    guard store.connected, let scan = store.snapshot, !scan.partial else {
      return (LightkeeperMark.unavailable, store.connected ? "Partial scan" : "Offline")
    }
    // Use the service scan for the closed menu so no UI timer runs in the background.
    return scan.targets.contains { $0.schedule.isDueSoon(scan.capturedAt) }
      ? (LightkeeperMark.dueSoon, "Stop due soon") : (LightkeeperMark.beacon, "")
  }

  var body: some Scene {
    MenuBarExtra {
      MenuPanel().environmentObject(store)
    } label: {
      let indicator = menuIndicator
      MenuBarLabel(image: indicator.image, count: store.portCount, warning: indicator.warning)
    }.menuBarExtraStyle(.window)
    Window("Lightkeeper", id: "desktop") {
      Desktop().environmentObject(store).frame(minWidth: 490, minHeight: 420)
    }.defaultSize(width: 940, height: 530).windowResizability(.contentMinSize)
    Settings {
      VStack(alignment: .leading, spacing: 14) {
        Label {
          Text("Lightkeeper").font(Panel.title)
        } icon: {
          Image(nsImage: LightkeeperMark.beacon).renderingMode(.template).foregroundStyle(Color.brand)
        }
        Text(
          "Lightkeeper uses a local service to monitor TCP listeners. Closing this app leaves committed deadlines in place. Use No limit to release a schedule."
        )
        Text("If the service is offline, deadlines cannot be enforced until it reconnects.")
          .foregroundStyle(.secondary)
        Button("Reconnect") { store.connect() }.buttonStyle(PanelButtonStyle())
      }.font(Panel.detail).fixedSize(horizontal: false, vertical: true).padding(20).frame(width: 380)
    }
  }
}
