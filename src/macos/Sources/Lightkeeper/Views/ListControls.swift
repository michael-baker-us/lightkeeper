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
            Text(item.rawValue).font(Panel.control)
              .foregroundStyle(selected ? Color.brand : Color.detail)
              .padding(.horizontal, 5).frame(height: Panel.target)
              .overlay(alignment: .bottom) {
                if selected { Capsule().fill(Color.brand).frame(height: 2) }
              }.contentShape(Rectangle())
          }.buttonStyle(.plain).accessibilityAddTraits(selected ? .isSelected : [])
        }
      }
    }
    .fixedSize().accessibilityElement(children: .contain).accessibilityLabel("Filter ports")
    .onChange(of: store.display.showProtected, initial: true) {
      if !store.display.showProtected && filter == .protected { filter = .all }
    }
  }
}

struct ProtectedVisibility: View {
  @EnvironmentObject var store: Store
  @Binding var filter: Filter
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
          ViewThatFits(in: .horizontal) {
            Text(label)
            Text("\(action) \(count)")
          }.monospacedDigit().foregroundStyle(visible ? PortStyle.protected.ink : Color.detail)
        }.font(Panel.control).frame(height: Panel.target).contentShape(Rectangle())
      }
      .buttonStyle(.plain)
      .accessibilityLabel("\(label) port\(count == 1 ? "" : "s")")
      .help("\(label) ports. Protected ports are read-only.")
    }
  }
}

struct ViewButton: View {
  @EnvironmentObject var store: Store
  @Binding var showing: Bool
  var section = SectionMode.ports

  private var changed: Bool {
    switch section {
    case .projects: return store.projectDisplay != ProjectDisplay()
    case .files: return store.fileDisplay != FileDisplay()
    case .ports:
      let options = store.display
      return options.grouped || options.fullProcess || options.column != .port || !options.ascending
    }
  }

  var body: some View {
    Button { showing.toggle() } label: {
      HStack(spacing: 4) {
        Image(systemName: "slider.horizontal.3")
        Text("View")
        Image(systemName: showing ? "chevron.up" : "chevron.down").font(Panel.chevron)
      }
      .font(Panel.control).foregroundStyle(showing || changed ? Color.brand : Color.detail)
      .frame(height: Panel.target).contentShape(Rectangle())
    }.buttonStyle(.plain).help(section == .ports ? "Sort, group and show full process names" : "Sort and group " + section.rawValue.lowercased())
      .accessibilityLabel("View options").accessibilityValue(showing ? "Expanded" : "Collapsed")
  }
}

struct ViewOptions: View {
  @EnvironmentObject var store: Store
  let items: [ListenerItem]
  var compact = false

  var body: some View {
    let ids = items.filter { $0.listener == nil }.map(\.id)
    HStack(spacing: 6) {
      GroupedViewOptions(column: $store.display.column, ascending: $store.display.ascending,
        grouping: $store.display.grouping, scope: .ports, groupIDs: ids,
        help: "Group ports by project, or by process outside Git")
      if compact {
        Button { store.display.fullProcess.toggle() } label: {
          Image(systemName: "text.alignleft").font(Panel.icon)
            .foregroundStyle(store.display.fullProcess ? Color.brand : Color.detail)
            .panelControl(width: Panel.target, fill: store.display.fullProcess ? Color.brand.opacity(0.13) : Panel.surface)
        }.buttonStyle(.plain).accessibilityLabel("Full process names")
          .accessibilityValue(store.display.fullProcess ? "On" : "Off")
          .help(store.display.fullProcess ? "Shorten process names" : "Show full process names")
      } else {
        Toggle("Full names", isOn: $store.display.fullProcess)
          .toggleStyle(.checkbox).controlSize(.small).font(Panel.control).fixedSize()
          .help("Show full process names").accessibilityLabel("Show full process names")
      }
    }
  }
}

struct GroupedViewOptions<Field, Grouping>: View
where Field: RawRepresentable & CaseIterable & Hashable, Field.RawValue == String,
  Grouping: RawRepresentable & CaseIterable & Hashable, Grouping.RawValue == String {
  @Binding var column: Field
  @Binding var ascending: Bool
  @Binding var grouping: Grouping
  @EnvironmentObject private var store: Store
  let scope: GroupExpansion.Scope
  let groupIDs: [String]
  let help: String

  var body: some View {
    HStack(spacing: 8) {
      Text("Sort by").foregroundStyle(Color.detail)
      SortControls(column: $column, ascending: $ascending)
      Spacer(minLength: 0)
      Text("Group by").foregroundStyle(Color.detail)
      Menu {
        Picker("Group by", selection: $grouping) {
          ForEach(Array(Grouping.allCases), id: \.self) { option in
            Text(option.rawValue).tag(option)
          }
        }.pickerStyle(.inline)
      } label: {
        HStack(spacing: 4) {
          Text(grouping.rawValue)
          Image(systemName: "chevron.down").font(Panel.chevron).accessibilityHidden(true)
        }.panelControl(width: Panel.fieldWidth)
      }.menuStyle(.button).menuIndicator(.hidden).buttonStyle(.plain)
        .accessibilityLabel("Group by").accessibilityValue(grouping.rawValue)
        .help(help)
      if !groupIDs.isEmpty {
        let closed = groupIDs.allSatisfy { !store.groupExpansion[scope, $0] }
        let label = closed ? "Expand all groups" : "Collapse all groups"
        Button {
          store.groupExpansion.setAll(expanded: closed)
        } label: {
          VStack(spacing: closed ? 1 : 0) {
            Image(systemName: closed ? "chevron.up" : "chevron.down")
            Image(systemName: closed ? "chevron.down" : "chevron.up")
          }.font(.system(size: 8, weight: .bold)).foregroundStyle(Color.brand)
            .panelControl(width: Panel.target)
        }.buttonStyle(.plain).accessibilityLabel(label).help(label + " across Projects, Ports and Files")
      }
    }.controlSize(.small).font(Panel.control).frame(maxWidth: 430, alignment: .leading)
  }
}

struct SortControls<Field: RawRepresentable & CaseIterable & Hashable>: View where Field.RawValue == String {
  @Binding var column: Field
  @Binding var ascending: Bool

  var body: some View {
    let field = column.rawValue
    HStack(spacing: 4) {
      Menu {
        // labelsHidden() also hides the individual inline menu titles on macOS.
        Picker("Sort by", selection: $column) {
          ForEach(Array(Field.allCases), id: \.self) { column in
            Text(column.rawValue).tag(column)
          }
        }.pickerStyle(.inline)
      } label: {
        HStack(spacing: 4) {
          Text(field)
          Image(systemName: "chevron.down").font(Panel.chevron)
            .accessibilityHidden(true)
        }.panelControl(width: field == ProjectSort.activity.rawValue ? 88 : Panel.fieldWidth)
      }
      .menuStyle(.button).menuIndicator(.hidden).buttonStyle(.plain)
      .accessibilityLabel("Sort by").accessibilityValue(field)
      .help("Sort by \(field). Choose a different field.")

      Button { ascending.toggle() } label: {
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

struct GroupHeaderLabel<Trailing: View>: View {
  let title: String
  let symbol: String
  let open: Bool
  var trailingInset: CGFloat = 13
  @ViewBuilder var trailing: Trailing

  var body: some View {
    HStack(spacing: 6) {
      Image(systemName: open ? "chevron.down" : "chevron.right")
        .font(Panel.chevron).frame(width: 10)
      Image(systemName: symbol).font(Panel.icon)
      Text(verbatim: title).truncationMode(.middle)
      Spacer(minLength: 0)
      trailing
    }.lineLimit(1).font(Panel.control).monospacedDigit().foregroundStyle(Color.brand)
      .padding(.leading, 13).padding(.trailing, trailingInset)
      .frame(height: Panel.target).contentShape(Rectangle())
  }
}

struct GroupRow: View {
  @EnvironmentObject var store: Store
  let item: ListenerItem
  let open: Bool
  var menu = false
  var memoryColumn = false
  var selected = false

  var body: some View {
    let inlineMemory = !memoryColumn && store.display.column == .rss
    let summary = menu && inlineMemory ? item.portCount : item.summary
    GroupHeaderLabel(title: item.owner, symbol: item.groupSymbol,
      open: open, trailingInset: menu ? 30 : 8) {
      Text(inlineMemory ? "\(summary) · \(item.memory)" : summary)
        .foregroundStyle(Color.detail).fixedSize()
      if memoryColumn {
        Text(item.memory).foregroundStyle(Color.detail)
          .frame(width: Column.rss.size, alignment: .trailing)
      }
      Status(group: item)
        .frame(width: menu ? Panel.badgeWidth : Column.stop.size, alignment: .trailing)
    }.background(Color.brand.opacity(selected ? 0.13 : 0.065))
      .help("\(item.owner) · \(item.summary) · \(item.memory)")
      .accessibilityElement(children: .combine)
      .accessibilityHint(open ? "Collapse group" : "Expand group")
  }
}

struct GroupInspector: View {
  let item: ListenerItem
  var body: some View {
    ScrollView {
      VStack(alignment: .leading, spacing: 8) {
        Label(item.owner, systemImage: item.groupSymbol).font(Panel.title)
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
