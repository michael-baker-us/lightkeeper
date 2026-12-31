import SwiftUI

@main struct LightkeeperApp: App {
  @StateObject private var store = Store()

  var body: some Scene {
    MenuBarExtra {
      MenuPanel().environmentObject(store)
    } label: {
      MenuBarLabel(store: store)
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
