import SwiftUI

struct Inspector: View {
  @EnvironmentObject var store: Store
  let row: Listener
  func prop(_ k: String, _ v: String) -> some View {
    HStack(alignment: .firstTextBaseline, spacing: 5) {
      Text(k).foregroundStyle(Color.detail).fixedSize()
      Spacer(minLength: 2)
      Text(v).multilineTextAlignment(.trailing).textSelection(.enabled)
    }
  }
  var body: some View {
    let t = row.target
    ScrollView {
      VStack(alignment: .leading, spacing: 6) {
        HStack(spacing: 10) {
          Image(systemName: t.reason == nil ? "folder" : "shield").font(Panel.title).foregroundStyle(
            t.portStyle.ink
          ).frame(width: 30, height: 30).background(
            t.portStyle.fill, in: RoundedRectangle(cornerRadius: 8))
          VStack(alignment: .leading, spacing: 1) {
            Text(t.owner).font(Panel.title).textSelection(.enabled)
            Text(t.scope).font(Panel.port).foregroundStyle(t.portStyle.ink)
          }
        }.padding(.bottom, 3)
        prop("Process", "\(t.executable ?? "—") · PID \(t.pid)")
        if let start = t.startedAt {
          prop(
            "Running for",
            Duration.seconds(max(0, store.now.timeIntervalSince(start))).formatted(
              .units(allowed: [.hours, .minutes, .seconds], maximumUnitCount: 2)))
        }
        prop("Memory", t.memory)
        Divider().padding(.vertical, 3)
        Text(t.projectRoot == nil ? "Directory" : "Repository").foregroundStyle(Color.detail)
        Text(t.path ?? "Unavailable").monospaced().textSelection(.enabled)
        if let branch = t.branch {
          Label(branch, systemImage: "arrow.triangle.branch").foregroundStyle(Color.brand)
            .textSelection(.enabled)
        }
        if let command = t.command, command != t.executable {
          Text(command).monospaced().textSelection(.enabled)
        }
        Text(t.endpoints.map(\.label).joined(separator: ", ")).monospaced().foregroundStyle(
          Color.detail
        ).textSelection(.enabled)
        let path = t.path.flatMap { FileManager.default.isReadableFile(atPath: $0) ? $0 : nil }
        let url = t.url(port: row.port)
        if path != nil || url != nil {
          HStack {
            if let path {
              Button("Reveal in Finder") {
                NSWorkspace.shared.activateFileViewerSelecting([URL(fileURLWithPath: path)])
              }
            }
            if let url {
              Button("Open in browser") { NSWorkspace.shared.open(url) }
            }
          }.buttonStyle(PanelButtonStyle())
        }
        Divider().padding(.vertical, 3)
        HStack {
          Text("Stop schedule").font(Panel.heading)
          Spacer()
          Status(t: t)
        }
        if let date = t.schedule.deadline {
          prop("Stops", date.formatted(date: .abbreviated, time: .standard))
        }
        ScheduleEditor(t, now: store.now)
      }.font(Panel.detail).padding(14).frame(maxWidth: .infinity, alignment: .leading)
    }
  }
}
