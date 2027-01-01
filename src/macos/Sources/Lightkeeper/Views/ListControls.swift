import SwiftUI

// One workspace per app session. Each tab retains its own search and filter.
struct WorkspaceNavigation {
  var section = SectionMode.projects
  var showingView = false
  var portQuery = ""
  var projectQuery = ""
  var fileQuery = ""
  var portFilter = Filter.all
  var projectFilter = ProjectFilter.all
  var fileFilter = FileFilter.all
  var selectedProject: String?

  func scope(for section: SectionMode) -> ViewScope {
    switch section {
    case .projects: return .projects(projectFilter, projectQuery)
    case .ports: return .ports(portFilter, portQuery)
    case .files: return .files(fileFilter, fileQuery)
    }
  }

  static func search(_ section: SectionMode) -> WritableKeyPath<Self, String> {
    switch section {
    case .projects: return \.projectQuery
    case .ports: return \.portQuery
    case .files: return \.fileQuery
    }
  }
}

// Use the same two rows in every tab. In the popover View lives above the
// filters, while in the window it belongs to the trailing actions.
struct ListToolbar<Filters: View, Actions: View, Options: View>: View {
  let scope: ViewScope
  let compact: Bool
  @Binding var showingView: Bool
  @ViewBuilder let filters: Filters
  @ViewBuilder let actions: Actions
  @ViewBuilder let options: Options

  var body: some View {
    VStack(spacing: 0) {
      if compact && showingView { options.padding(.horizontal, 14).padding(.top, 2) }
      HStack(spacing: 7) {
        filters.layoutPriority(1)
        Spacer(minLength: 0)
        actions
        if !compact { ViewButton(showing: $showingView, scope: scope) }
      }.lineLimit(1).font(Panel.caption).foregroundStyle(Color.detail)
        .padding(.leading, 9).padding(.trailing, compact ? 8 : 14)
        .padding(.top, compact ? (showingView ? 3 : 5) : 4)
        .padding(.bottom, compact ? 0 : 4)
      if !compact && showingView {
        options.frame(maxWidth: .infinity, alignment: .trailing)
          .padding(.horizontal, 14).padding(.bottom, 3)
      }
      Divider()
    }
  }
}

struct FilterButtons<Choice: RawRepresentable & Hashable>: View where Choice.RawValue == String {
  let choices: [Choice]
  @Binding var selection: Choice
  let count: (Choice) -> Int
  let hint: (Choice) -> String

  var body: some View {
    ViewThatFits(in: .horizontal) {
      buttons(counts: true).fixedSize()
      buttons(counts: false)
    }
  }

  private func buttons(counts: Bool) -> some View {
    HStack(spacing: 1) {
      ForEach(choices, id: \.self) { choice in
        let selected = selection == choice
        let total = count(choice)
        Button { selection = choice } label: {
          Text(counts ? "\(choice.rawValue) \(total)" : choice.rawValue)
            .font(Panel.control).monospacedDigit()
            .foregroundStyle(selected ? Color.brand : Color.detail)
            .padding(.horizontal, 5).frame(height: Panel.target)
            .overlay(alignment: .bottom) {
              if selected { Capsule().fill(Color.brand).frame(height: 2) }
            }.contentShape(Rectangle())
        }.buttonStyle(.plain).accessibilityValue("\(total)")
          .accessibilityAddTraits(selected ? .isSelected : []).help(hint(choice))
      }
    }
  }
}

struct ListenerToolbar: View {
  @EnvironmentObject var store: Store
  @Binding var filter: Filter
  @Binding var showingView: Bool
  let query: String
  let matches: [Listener]
  let items: [ListenerItem]
  var compact = false

  var body: some View {
    ListToolbar(scope: .ports(filter, query), compact: compact, showingView: $showingView) {
      ListenerFilters(filter: $filter, matches: matches)
    } actions: {
      ProtectedVisibility().padding(.trailing, 6)
    } options: {
      ViewOptions(items: items)
    }
    .onAppear { store.loadPortPins() }
    .onChange(of: query) { if !query.isEmpty { revealMatches() } }
    .onChange(of: filter) { if filter != .all { revealMatches() } }
  }

  private func revealMatches() {
    guard store.display.grouped else { return }
    store.groupExpansion.reveal(.ports, ids: items.filter { $0.listener == nil }.map(\.id))
  }
}

struct ListenerFilters: View {
  @EnvironmentObject var store: Store
  @Binding var filter: Filter
  var matches: [Listener] = []

  var body: some View {
    let choices = Filter.allCases.filter { $0 != .protected || store.display.showProtected }
    FilterButtons(choices: choices, selection: $filter) { choice in
      Set(matches.lazy.filter { choice.allows($0) }.map(\.port)).count
    } hint: { choice in
      choice == .all ? "All visible ports" : choice.rawValue
    }.accessibilityElement(children: .contain).accessibilityLabel("Filter ports")
    .onChange(of: store.display.showProtected, initial: true) {
      if !store.display.showProtected && filter == .protected { filter = .all }
    }
  }
}

struct ProtectedVisibility: View {
  @EnvironmentObject var store: Store
  var body: some View {
    let count = store.protectedPortCount
    let visible = store.display.showProtected
    let action = visible ? "Hide" : "Show"
    let label = "\(action) \(count) protected"
    if count > 0 {
      Button {
        store.toggleProtectedPorts()
      } label: {
        HStack(spacing: 4) {
          Image(systemName: visible ? "shield.fill" : "shield")
            .foregroundStyle(PortStyle.protected.ink)
          ViewThatFits(in: .horizontal) {
            Text(label).fixedSize()
            Text("\(action) \(count)").fixedSize()
            Text("\(count)").fixedSize()
          }.monospacedDigit().foregroundStyle(visible ? PortStyle.protected.ink : Color.detail)
        }.font(Panel.control).frame(minWidth: Panel.target, minHeight: Panel.target).contentShape(Rectangle())
      }
      .buttonStyle(.plain)
      .accessibilityLabel("\(label) port\(count == 1 ? "" : "s")")
      .help("\(label) ports. Protected ports are read-only.")
    }
  }
}

enum ViewScope {
  case projects(ProjectFilter, String)
  case ports(Filter, String)
  case files(FileFilter, String)

  @MainActor func summary(_ store: Store) -> ViewSummary {
    switch self {
    case let .projects(filter, query):
      let options = store.projectDisplay
      return ViewSummary(group: options.grouping == .none ? nil : options.grouping.rawValue,
        sort: options.activeColumn.title(ascending: options.ascending), ascending: options.ascending,
        customized: options != ProjectDisplay(), filter: filter == .all ? nil : filter.rawValue,
        query: query, visibility: store.showHiddenProjects ? "Including hidden projects" : nil)
    case let .ports(filter, query):
      let options = store.display
      return ViewSummary(group: options.grouped ? options.grouping.rawValue : nil,
        sort: options.column.rawValue, ascending: options.ascending,
        customized: options.grouped != DisplayOptions().grouped || options.fullProcess
          || options.column != .port || !options.ascending,
        filter: filter == .all ? nil : filter.rawValue, query: query,
        visibility: options.showProtected ? "Including protected ports" : nil,
        fullProcess: options.fullProcess)
    case let .files(filter, query):
      let options = store.fileDisplay
      return ViewSummary(group: options.grouping == .none ? nil : options.grouping.rawValue,
        sort: options.activeColumn.rawValue, ascending: options.ascending,
        customized: options.grouping != .tool || options.activeColumn != .name || !options.ascending,
        filter: filter == .all ? nil : filter.rawValue,
        query: query)
    }
  }
}

struct ViewSummary {
  let group: String?
  let sort: String
  let ascending: Bool
  let customized: Bool
  let filter: String?
  let query: String
  var visibility: String?
  var fullProcess = false

  private var searching: Bool { !query.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }
  var filtered: Bool { filter != nil || searching || visibility != nil }
  var details: String {
    [
      group.map { "Grouped by \($0)" } ?? "Ungrouped",
      "Sorted by \(sort), \(ascending ? "ascending" : "descending")",
      filter.map { "Filter: \($0)" }, searching ? "Search active" : nil,
      visibility, fullProcess ? "Full process names" : nil,
    ].compactMap { $0 }.joined(separator: "\n")
  }
}

struct ViewButton: View {
  @EnvironmentObject var store: Store
  @Binding var showing: Bool
  let scope: ViewScope

  var body: some View {
    let summary = scope.summary(store)
    Button { showing.toggle() } label: {
      HStack(spacing: 3) {
        Image(systemName: summary.filtered ? "line.3.horizontal.decrease.circle.fill" : "slider.horizontal.3")
          .font(Panel.icon).frame(width: 14)
        Text("View")
        if let group = summary.group {
          Text(group).font(Panel.caption.weight(.medium))
            .foregroundStyle(Color.brand)
            .frame(width: 56, height: 17)
            .background(Color.brand.opacity(0.11), in: Capsule())
        }
        Image(systemName: showing ? "chevron.up" : "chevron.down").font(Panel.chevron)
      }
      .font(Panel.control)
      .foregroundStyle(showing || summary.customized || summary.filtered ? Color.brand : Color.detail)
      .frame(height: Panel.target).contentShape(Rectangle())
    }.buttonStyle(.plain).fixedSize().help(summary.details)
      .accessibilityLabel("View options")
      .accessibilityValue((showing ? "Expanded. " : "Collapsed. ") + summary.details)
  }
}

struct ViewOptions: View {
  @EnvironmentObject var store: Store
  let items: [ListenerItem]

  var body: some View {
    let ids = items.filter { $0.listener == nil }.map(\.id)
    GroupedViewOptions(column: $store.display.column, sortOptions: Column.allCases, ascending: $store.display.ascending,
      grouping: $store.display.grouping, scope: .ports, groupIDs: ids,
      help: "Group ports by project, or by process outside Git")
  }
}

struct GroupedViewOptions<Field, Grouping>: View
where Field: RawRepresentable & Hashable, Field.RawValue == String,
  Grouping: RawRepresentable & CaseIterable & Hashable, Grouping.RawValue == String {
  @Binding var column: Field
  let sortOptions: [Field]
  @Binding var ascending: Bool
  @Binding var grouping: Grouping
  @EnvironmentObject private var store: Store
  let scope: GroupExpansion.Scope
  let groupIDs: [String]
  let help: String

  var body: some View {
    HStack(spacing: 8) {
      Text("Sort by").foregroundStyle(Color.detail)
      SortControls(column: $column, sortOptions: sortOptions, ascending: $ascending,
        withinGroups: scope != .ports && scope != .projects(.none) && scope != .files(.none))
      Spacer(minLength: 0)
      if scope == .ports {
        Button { store.display.fullProcess.toggle() } label: {
          Image(systemName: "text.alignleft").font(Panel.icon)
            .foregroundStyle(store.display.fullProcess ? Color.brand : Color.detail)
            .panelControl(width: Panel.target, fill: store.display.fullProcess ? Color.brand.opacity(0.13) : Panel.surface)
        }.buttonStyle(.plain).accessibilityLabel("Full process names")
          .accessibilityValue(store.display.fullProcess ? "On" : "Off")
          .help(store.display.fullProcess ? "Shorten process names" : "Show full process names")
      }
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
      if scope != .projects(.none) && scope != .files(.none) && (scope != .ports || store.display.grouped) {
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
          .disabled(groupIDs.isEmpty)
      }
    }.controlSize(.small).font(Panel.control).frame(maxWidth: 430, alignment: .leading)
  }
}

struct SortControls<Field: RawRepresentable & Hashable>: View where Field.RawValue == String {
  @Binding var column: Field
  let sortOptions: [Field]
  @Binding var ascending: Bool
  var withinGroups = false

  private func title(_ option: Field) -> String {
    (option as? ProjectSort)?.title(ascending: ascending) ?? option.rawValue
  }

  var body: some View {
    let field = title(column)
    let projectSort = column as? ProjectSort
    let wide = projectSort == .activity || projectSort == .runningFirst
    HStack(spacing: 4) {
      Menu {
        // labelsHidden() also hides the individual inline menu titles on macOS.
        Picker("Sort by", selection: $column) {
          ForEach(sortOptions, id: \.self) { column in
            Text(title(column)).tag(column)
          }
        }.pickerStyle(.inline)
      } label: {
        HStack(spacing: 4) {
          Text(field)
          Image(systemName: "chevron.down").font(Panel.chevron)
            .accessibilityHidden(true)
        }.panelControl(width: wide ? 92 : Panel.fieldWidth)
      }
      .menuStyle(.button).menuIndicator(.hidden).buttonStyle(.plain)
      .accessibilityLabel("Sort by").accessibilityValue(field)
      .help(withinGroups ? "Sort items within each group. Headings keep their own order."
        : "Sort by \(field). Choose a different field.")

      Button { ascending.toggle() } label: {
        Image(systemName: ascending ? "arrow.up" : "arrow.down")
          .font(Panel.icon).foregroundStyle(Color.brand)
          .panelControl(width: Panel.target)
      }.buttonStyle(.plain)
        .accessibilityLabel("Sort direction")
        .accessibilityValue(ascending ? "Ascending" : "Descending")
        .help(withinGroups ? "Reverse group headings and the items inside each group."
          : ascending ? "Ascending. Click to sort descending." : "Descending. Click to sort ascending.")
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
      Button("Clear filters") {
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
  let hasPins: Bool
  var trailingInset: CGFloat = 13
  @ViewBuilder var trailing: Trailing

  var body: some View {
    HStack(spacing: 6) {
      Image(systemName: open ? "chevron.down" : "chevron.right")
        .font(Panel.chevron).frame(width: 10)
      Image(systemName: symbol).font(Panel.icon).frame(width: 15)
      Text(verbatim: title).truncationMode(.middle)
      if !open && hasPins {
        Image(systemName: "pin.fill").font(Panel.caption).accessibilityLabel("Contains pinned items")
      }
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
    // Keep group memory aligned with the individual rows' Memory column.
    let inset: CGFloat = menu ? 30 : memoryColumn ? 14 + 6 + (Column.stop.size ?? 0) : 14
    GroupHeaderLabel(title: item.owner, symbol: item.groupSymbol,
      open: open, hasPins: item.pinned, trailingInset: inset) {
      Text(inlineMemory ? "\(item.summary) · \(item.memory)" : item.summary)
        .foregroundStyle(Color.detail).fixedSize()
      if memoryColumn {
        Text(item.memory).foregroundStyle(Color.detail)
          .frame(width: Column.rss.size, alignment: .trailing)
      }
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
        if let source = item.groupSource {
          Text(source).monospaced().textSelection(.enabled)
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
        Text(item.protected == item.processes
          ? "Select a port in this group to inspect its process."
          : "Select a port in this group to inspect its process or edit its schedule.")
          .foregroundStyle(Color.detail)
      }.font(Panel.detail).padding(14).frame(maxWidth: .infinity, alignment: .leading)
    }
  }
}
