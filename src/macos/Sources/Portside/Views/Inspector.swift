import SwiftUI

struct Inspector: View {
  @EnvironmentObject var store: Store
  let row: Listener
  func prop(_ k: String, _ v: String) -> some View {
    HStack(alignment: .firstTextBaseline, spacing: 12) {
      Text(k).foregroundStyle(.secondary)
      Spacer(minLength: 2)
      Text(v).multilineTextAlignment(.trailing).textSelection(.enabled)
    }
  }
  var body: some View {
    let t = row.target
    ScrollView {
      VStack(alignment: .leading, spacing: 9) {
        HStack(spacing: 10) {
          Image(systemName: t.reason == nil ? "folder" : "shield").font(.title2).foregroundStyle(
            Color.brand
          ).frame(width: 38, height: 38).background(
            Color.brand.opacity(0.13), in: RoundedRectangle(cornerRadius: 10))
          VStack(alignment: .leading, spacing: 3) {
            Text(t.owner).font(.title3.weight(.semibold)).textSelection(.enabled)
            Text(t.scope).monospaced().foregroundStyle(.secondary)
          }
        }.padding(.bottom, 7)
        prop("Process", "\(t.executable ?? "—") · PID \(t.pid)")
        if let start = t.startedAt {
          prop(
            "Running for",
            Duration.seconds(max(0, store.now.timeIntervalSince(start))).formatted(
              .units(allowed: [.hours, .minutes, .seconds], maximumUnitCount: 2)))
        }
        prop("Memory", t.memory)
        TimelineView(.periodic(from: .now, by: 1)) { _ in
          HStack {
            Text("Current limit").foregroundStyle(.secondary)
            Spacer()
            Status(t: t, now: store.now)
          }
        }
        if let date = t.schedule.deadline {
          prop("Stops", date.formatted(date: .abbreviated, time: .standard))
        }
        Divider().padding(.vertical, 4)
        Text(t.projectRoot == nil ? "Directory" : "Repository").foregroundStyle(.secondary)
        Text(t.path ?? "Unavailable").monospaced().textSelection(.enabled)
        if let branch = t.branch {
          Label(branch, systemImage: "arrow.triangle.branch").foregroundStyle(Color.brand)
            .textSelection(.enabled)
        }
        Text(t.command ?? t.executable ?? "—").monospaced().textSelection(.enabled)
        Text(t.endpoints.map(\.label).joined(separator: ", ")).monospaced().foregroundStyle(
          .secondary
        ).textSelection(.enabled)
        HStack {
          if let path = t.path, FileManager.default.isReadableFile(atPath: path) {
            Button("Reveal in Finder") {
              NSWorkspace.shared.activateFileViewerSelecting([URL(fileURLWithPath: path)])
            }
          }
          if let url = t.url(port: row.port) {
            Button("Open in browser") { NSWorkspace.shared.open(url) }
          }
        }.controlSize(.small)
        Divider().padding(.vertical, 5)
        Text("Stop schedule").font(.headline)
        ScheduleEditor(t, now: store.now)
      }.font(.callout).padding(18).frame(maxWidth: .infinity, alignment: .leading)
    }
  }
}
