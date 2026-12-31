import SwiftUI

struct ViewOptionsMenu: View {
  @EnvironmentObject var store: Store
  var body: some View {
    Menu {
      Toggle("Show Full Process Names", isOn: $store.display.fullProcess)
      Toggle("Group by Repository", isOn: $store.display.grouped)
      Toggle("Hide Protected Ports", isOn: $store.display.hideProtected)
      Divider()
      Picker(
        "Sort By",
        selection: Binding(
          get: { store.display.column },
          set: { if $0 != store.display.column { store.display.sort(by: $0) } }
        )
      ) {
        ForEach(Column.allCases, id: \.self) { column in
          Text(column.rawValue).tag(column)
        }
      }
      Picker("Order", selection: $store.display.ascending) {
        Text("Ascending").tag(true)
        Text("Descending").tag(false)
      }
    } label: {
      Image(systemName: "slider.horizontal.3")
        .foregroundStyle(
          store.display.grouped || store.display.fullProcess || store.display.hideProtected
            ? Color.brand : Color.secondary
        )
        .frame(width: 24, height: 22)
    }.menuStyle(.borderlessButton).menuIndicator(.hidden).fixedSize()
      .help("View Options").accessibilityLabel("View Options")
  }
}

struct ProcessName: View {
  let target: Target
  let full: Bool

  var body: some View {
    let name = target.executable ?? "PID \(target.pid)"
    Text(name).lineLimit(full ? nil : 1)
      .fixedSize(horizontal: false, vertical: full)
      .multilineTextAlignment(.leading).help(name)
  }
}

struct GroupRow: View {
  @EnvironmentObject var store: Store
  let item: ListenerItem
  let open: Bool
  var compact = false
  var body: some View {
    HStack(spacing: 9) {
      Image(systemName: open ? "chevron.down" : "chevron.right")
        .font(.caption.bold()).foregroundStyle(Color.brand).frame(width: 12)
      Image(systemName: "folder").foregroundStyle(Color.brand)
      VStack(alignment: .leading, spacing: 3) {
        Text(item.owner).fontWeight(.semibold)
        Text(item.summary).font(.caption).foregroundStyle(.secondary)
      }.frame(maxWidth: .infinity, alignment: .leading)
      if !compact {
        Text(item.memory).monospacedDigit().frame(width: 78, alignment: .leading)
      }
      if let next = item.next {
        TimelineView(.periodic(from: .now, by: 1)) { _ in
          Text("Next " + next.caption(store.now).replacingOccurrences(of: " left", with: ""))
            .monospacedDigit().font(.callout).foregroundStyle(Color.brand)
        }.frame(width: 100, alignment: .trailing)
      } else {
        Text(item.protected == item.processes ? "Protected" : "No limit")
          .font(.callout).foregroundStyle(.secondary).frame(width: 100, alignment: .trailing)
      }
    }.lineLimit(1).frame(height: 50).contentShape(Rectangle())
      .accessibilityElement(children: .combine)
      .accessibilityHint(open ? "Collapse group" : "Expand group")
  }
}

struct GroupInspector: View {
  let item: ListenerItem
  var body: some View {
    ScrollView {
      VStack(alignment: .leading, spacing: 12) {
        Label(item.owner, systemImage: "folder").font(.title3.weight(.semibold))
          .foregroundStyle(Color.brand)
        Text(item.summary).foregroundStyle(.secondary)
        if let target = item.members.first?.target {
          Text(target.projectRoot ?? "\(target.executable ?? "Process") · PID \(target.pid)")
            .monospaced().textSelection(.enabled)
        }
        Divider()
        LabeledContent("Memory", value: item.memory)
        LabeledContent("Scheduled", value: String(item.timed))
        LabeledContent("Protected", value: String(item.protected))
        if let deadline = item.next?.deadline {
          LabeledContent(
            "Next stop", value: deadline.formatted(date: .abbreviated, time: .shortened))
        }
        Divider()
        Text("Ports").font(.headline)
        Text(item.ports.map { ":\($0)" }.joined(separator: ", ")).monospaced().textSelection(
          .enabled)
        Text("Select a port in this group to inspect its process or edit its schedule.")
          .foregroundStyle(.secondary)
      }.font(.callout).padding(18).frame(maxWidth: .infinity, alignment: .leading)
    }
  }
}
