import SwiftUI

struct ListenerFilters: View {
  @EnvironmentObject var store: Store
  @Binding var filter: Filter
  var body: some View {
    HStack(spacing: 1) {
      ForEach(Filter.allCases, id: \.self) { item in
        if item != .protected || store.display.showProtected {
          let selected = item == filter
          Button { filter = item } label: {
            Text(item.rawValue).padding(.horizontal, 7).segment(selected: selected)
          }.buttonStyle(.plain).accessibilityAddTraits(selected ? .isSelected : [])
        }
      }
    }
    .segmentTrack()
    .fixedSize().accessibilityElement(children: .contain).accessibilityLabel("Filter ports")
    .onChange(of: store.display.showProtected, initial: true) {
      if !store.display.showProtected && filter == .protected { filter = .all }
    }
  }
}

struct ProtectedVisibility: View {
  @EnvironmentObject var store: Store
  @Binding var filter: Filter
  var compact = false

  var body: some View {
    let count = store.protectedPortCount
    let visible = store.display.showProtected
    let action = visible ? "Hide" : "Show"
    let label = "\(action) \(count) protected"
    if count > 0 {
      Button {
        store.display.showProtected.toggle()
        if !visible || filter == .protected { filter = .all }
      } label: {
        HStack(spacing: 4) {
          Image(systemName: visible ? "shield.fill" : "shield")
            .foregroundStyle(PortStyle.protected.ink)
          Text(compact ? String(count) : label).monospacedDigit()
            .foregroundStyle(visible ? PortStyle.protected.ink : Color.primary)
        }.panelControl(fill: visible ? PortStyle.protected.fill : Panel.surface)
      }
      .buttonStyle(.plain).fixedSize()
      .accessibilityLabel("\(label) port\(count == 1 ? "" : "s")")
      .help("\(label) ports. Protected ports are read-only.")
    }
  }
}

struct ViewOptionsMenu: View {
  @EnvironmentObject var store: Store
  var body: some View {
    Menu {
      Toggle("Show Full Process Names", isOn: $store.display.fullProcess)
      Toggle("Group by Repository", isOn: $store.display.grouped)
      Toggle("Show Protected Ports", isOn: $store.display.showProtected)
    } label: {
      Image(systemName: "slider.horizontal.3")
        .foregroundStyle(
          store.display.grouped || store.display.fullProcess || store.display.showProtected
            ? Color.brand : Color.secondary
        )
        .panelIcon()
    }.menuStyle(.button).menuIndicator(.hidden).buttonStyle(.plain).fixedSize()
      .help("View Options").accessibilityLabel("View Options")
  }
}

struct SortControls: View {
  @EnvironmentObject var store: Store

  var body: some View {
    let ascending = store.display.ascending
    let field = store.display.column.rawValue
    HStack(spacing: 4) {
      Menu {
        Picker("Sort by", selection: $store.display.column) {
          ForEach(Column.allCases, id: \.self) { column in
            Text(column.rawValue).tag(column)
          }
        }.pickerStyle(.inline).labelsHidden()
      } label: {
        HStack(spacing: 4) {
          Text(field)
          Image(systemName: "chevron.down").font(Panel.chevron)
            .accessibilityHidden(true)
        }.panelControl(width: 68)
      }
      .menuStyle(.button).menuIndicator(.hidden).buttonStyle(.plain)
      .accessibilityLabel("Sort by").accessibilityValue(field)
      .help("Sort by \(field). Choose a different field.")

      Button { store.display.ascending.toggle() } label: {
        Image(systemName: ascending ? "arrow.up" : "arrow.down")
          .font(Panel.icon).foregroundStyle(Color.brand)
          .panelControl(width: Panel.target)
      }.buttonStyle(.plain)
        .accessibilityLabel("Sort direction")
        .accessibilityValue(ascending ? "Ascending" : "Descending")
        .help(ascending ? "Ascending. Click to sort descending." : "Descending. Click to sort ascending.")
    }.fixedSize()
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

struct NoMatches: View {
  @Binding var query: String
  @Binding var filter: Filter

  var body: some View {
    VStack(spacing: 8) {
      Text("No matching ports").font(Panel.heading)
      Button("Clear Filters") {
        query = ""
        filter = .all
      }.buttonStyle(.link).font(Panel.control)
    }.frame(maxWidth: .infinity).padding(.vertical, 14)
  }
}

struct StopColumn<Content: View>: View {
  @EnvironmentObject var store: Store
  let memory: String
  let compact: Bool
  @ViewBuilder var content: Content

  var body: some View {
    VStack(alignment: .trailing, spacing: 1) {
      content
      if compact && store.display.column == .rss {
        Text(memory).font(Panel.caption).monospacedDigit().foregroundStyle(Color.detail)
      }
    }
  }
}

struct GroupRow: View {
  @EnvironmentObject var store: Store
  let item: ListenerItem
  let open: Bool
  var compact = false
  var body: some View {
    HStack(spacing: 6) {
      Image(systemName: open ? "chevron.down" : "chevron.right")
        .font(Panel.chevron).foregroundStyle(Color.brand).frame(width: 12)
      Image(systemName: "folder").foregroundStyle(Color.brand)
      VStack(alignment: .leading, spacing: 1) {
        Text(item.owner).font(Panel.heading).help(item.owner)
        Text(item.summary).font(Panel.caption).foregroundStyle(Color.detail)
      }.frame(maxWidth: .infinity, alignment: .leading)
      if !compact {
        Text(item.memory).font(Panel.detail).monospacedDigit().frame(width: Column.rss.size, alignment: .trailing)
      }
      StopColumn(memory: item.memory, compact: compact) {
        Status(group: item)
      }.frame(width: Column.stop.size, alignment: .trailing)
    }.lineLimit(1).frame(minHeight: Panel.row).contentShape(Rectangle())
      .accessibilityElement(children: .combine)
      .accessibilityHint(open ? "Collapse group" : "Expand group")
  }
}

struct GroupInspector: View {
  let item: ListenerItem
  var body: some View {
    ScrollView {
      VStack(alignment: .leading, spacing: 8) {
        Label(item.owner, systemImage: "folder").font(Panel.title)
          .foregroundStyle(Color.brand)
        Text(item.summary).foregroundStyle(Color.detail)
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
        Text("Ports").font(Panel.heading)
        Text(item.ports.map { ":\($0)" }.joined(separator: ", ")).monospaced().textSelection(
          .enabled)
        Text("Select a port in this group to inspect its process or edit its schedule.")
          .foregroundStyle(Color.detail)
      }.font(Panel.detail).padding(14).frame(maxWidth: .infinity, alignment: .leading)
    }
  }
}
