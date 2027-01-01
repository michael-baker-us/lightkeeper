import SwiftUI

struct Inspector: View {
  @EnvironmentObject var store: Store
  let row: Listener

  private func property(_ label: String, _ value: String) -> some View {
    HStack(alignment: .firstTextBaseline, spacing: 8) {
      Text(label).foregroundStyle(Color.detail).fixedSize()
      Spacer(minLength: 0)
      Text(value).multilineTextAlignment(.trailing).textSelection(.enabled)
    }
  }

  var body: some View {
    let t = row.target
    ScrollView {
      VStack(alignment: .leading, spacing: 14) {
        VStack(alignment: .leading, spacing: 8) {
          HStack(alignment: .firstTextBaseline, spacing: 8) {
            Text(t.owner).font(Panel.title).textSelection(.enabled)
            Spacer(minLength: 0)
            Status(t: t).fixedSize()
          }
          ProcessScope(target: t)
          ScheduleEditor(t, now: store.now)
        }
        Divider()
        VStack(alignment: .leading, spacing: 7) {
          Text("Process").font(Panel.heading)
          property("Executable", t.executable ?? "Unavailable")
          if let start = t.startedAt {
            property("Running for", Duration.seconds(max(0, store.now.timeIntervalSince(start)))
              .formatted(.units(allowed: [.hours, .minutes, .seconds], maximumUnitCount: 2)))
              .help("Started " + start.formatted(date: .abbreviated, time: .standard))
          }
          property("Memory", t.memory)
          if let command = t.command, command != t.executable {
            property("Command", command)
          }
          property("Addresses", t.endpoints.map(\.label).joined(separator: ", "))
          if row.networkBound {
            Label(":\(String(row.port)) may be reachable from the network", systemImage: "network")
              .font(Panel.caption).foregroundStyle(Color.detail)
          }
          AddressLinks(row: row)
        }
        Divider()
        VStack(alignment: .leading, spacing: 7) {
          Text(t.projectRoot == nil ? "Directory" : "Repository").font(Panel.heading)
          if let branch = t.branch {
            Label(branch, systemImage: "arrow.triangle.branch").foregroundStyle(Color.detail)
              .textSelection(.enabled)
          }
          Text(t.path ?? "Unavailable").monospaced().textSelection(.enabled)
          RevealDirectory(target: t).buttonStyle(.link).font(Panel.control)
        }
      }.font(Panel.detail).padding(16).frame(maxWidth: .infinity, alignment: .leading)
    }
  }
}
