import SwiftUI

struct Desktop: View {
  @EnvironmentObject var store: Store
  @State var selected: String?
  @State var navigation = WorkspaceNavigation()
  private var search: Binding<String> {
    $navigation[dynamicMember: WorkspaceNavigation.search(store.desktopSection)]
  }
  @State var showingView = false
  @State private var showDetail = false
  var body: some View {
    let listeners = store.desktopSection == .ports ? store.rows : []
    let matches = Filter.all.matching(listeners, query: navigation.portQuery)
    let filter = navigation.portFilter
    let rows = filter == .all ? matches : matches.filter { filter.allows($0) }
    let list = rows.isEmpty ? [] : store.display.items(rows) { store.groupExpansion[.ports, $0] }
    let active =
      list.first { $0.id == selected }
      ?? list.first { item in
        selected != nil
          && (item.listener?.groupID == selected || item.members.contains { $0.id == selected })
      } ?? list.first
    VStack(spacing: 0) {
      if store.desktopSection == .files {
        FileList(library: store.files, query: $navigation.fileQuery, showingView: $showingView,
          compact: false, filter: $navigation.fileFilter)
      } else if store.desktopSection == .projects {
        WorkspaceList(query: $navigation.projectQuery, compact: false, showingView: $showingView, inspect: { row in
          store.inspectionRequest = row.id
        }, expanded: $navigation.selectedProject, filter: $navigation.projectFilter)
      } else {
        ListenerToolbar(filter: $navigation.portFilter, showingView: $showingView,
          query: navigation.portQuery, matches: matches, items: list)
        GeometryReader { g in
          let wide = g.size.width >= 810
          HStack(spacing: 0) {
            if wide || !showDetail || active == nil {
              browser(
                list, empty: listeners.isEmpty, wide: wide,
                room: wide && active != nil ? g.size.width - 321 : g.size.width)
            }
            if let active, wide || showDetail {
              Divider()
              VStack(alignment: .leading, spacing: 0) {
                if !wide {
                  Button { showDetail = false } label: {
                    Label("All listeners", systemImage: "chevron.left")
                      .font(Panel.control).frame(height: Panel.target).contentShape(Rectangle())
                  }.buttonStyle(.plain).foregroundStyle(Color.brand)
                    .padding(.horizontal, 14).padding(.top, 6)
                }
                if let listener = active.listener {
                  Inspector(row: listener).id(listener.id + String(store.session))
                } else {
                  GroupInspector(item: active)
                }
              }.frame(width: wide ? 320 : nil).background(.primary.opacity(0.035))
            }
          }
        }
      }
      if store.desktopSection == .files {
        Divider()
        FileFooter { Text("Right-click a file for more actions") }
      } else if store.desktopSection == .ports {
        Divider()
        Health {
          let count = Set(rows.map(\.port)).count
          Text("\(count) port\(count == 1 ? "" : "s")").monospacedDigit()
        }
      }
    }
    // Leave room for all three workspace tabs when the title would push them into overflow.
    .toolbar {
      ToolbarItem(placement: .principal) {
        Picker("Workspace", selection: $store.desktopSection) {
          ForEach(SectionMode.allCases, id: \.self) { section in
            Text(section.rawValue).tag(section)
          }
        }.pickerStyle(.segmented).labelsHidden()
          .frame(width: 178)
      }
    }
    .searchable(text: search, prompt: store.desktopSection.searchPrompt)
      .onChange(of: list.map(\.id), initial: true) {
        if store.desktopSection == .ports { selected = active?.id }
      }
      .onChange(of: store.inspectionRequest, initial: true) {
        guard let id = store.inspectionRequest else { return }
        store.inspectionRequest = nil
        store.desktopSection = .ports
        guard let row = store.rows.first(where: { $0.id == id }) else { return }
        if !row.matches(navigation.portQuery) { navigation.portQuery = "" }
        if !filter.allows(row) { navigation.portFilter = .all }
        if store.display.grouped { store.groupExpansion[.ports, row.groupID] = true }
        selected = id
        showDetail = true
      }
      .onAppear { store.visible("desktop", true) }.onDisappear { store.visible("desktop", false) }
      .tint(.brand)
  }
  func browser(_ list: [ListenerItem], empty: Bool, wide: Bool, room: CGFloat) -> some View {
    let column = store.display.column
    let ascending = store.display.ascending
    let processWidth = min(store.display.fullProcess ? 220 : 165, max(100, (room - 310) * 0.43))
    let columns = Column.allCases.filter {
      !($0 == .rss && room < 550 || $0 == .process && room < 470)
    }
    return VStack(alignment: .leading, spacing: 0) {
      HStack(spacing: 6) {
        ForEach(columns, id: \.self) { c in
          Button {
            store.display.selectHeader(c)
          } label: {
            let alignment: Alignment = c == .stop || c == .rss ? .trailing : .leading
            HStack(spacing: 4) {
              Text(c.rawValue)
              if column == c {
                Image(systemName: ascending ? "chevron.up" : "chevron.down").font(Panel.chevron)
              }
            }
            .foregroundStyle(column == c ? Color.brand : Color.detail)
            .frame(width: c == .process ? processWidth : c.size, height: Panel.target, alignment: alignment)
            .frame(maxWidth: c == .owner ? .infinity : nil, alignment: .leading)
            .contentShape(Rectangle())
          }.buttonStyle(.plain)
          .accessibilityValue(column == c ? (ascending ? "Ascending" : "Descending") : "")
        }
      }.font(Panel.control).foregroundStyle(Color.detail).padding(.leading, 34).padding(.trailing, 14)
      Divider()
      if empty {
        Empty()
        Spacer()
      } else if list.isEmpty {
        NoMatches(query: $navigation.portQuery, filter: $navigation.portFilter)
        Spacer()
      } else {
        ScrollViewReader { proxy in
          ScrollView {
            LazyVStack(spacing: 1) {
              ForEach(Array(list.enumerated()), id: \.element.id) { index, item in
                Button {
                  choose(item, wide: wide)
                } label: {
                  Group {
                    if let row = item.listener {
                      listenerRow(
                        row, child: item.parent != nil, columns: columns, processWidth: processWidth
                      ).foregroundStyle(Color.primary).padding(.leading, 30).padding(.trailing, 10)
                        .background(
                          selected == item.id ? Color.brand.opacity(0.13)
                            : index.isMultiple(of: 2) ? Color.clear : Color.primary.opacity(0.035),
                          in: Panel.shape).padding(.horizontal, 4)
                    } else {
                      GroupRow(item: item, open: store.groupExpansion[.ports, item.id],
                        memoryColumn: columns.contains(.rss), selected: selected == item.id)
                    }
                  }
                  .overlay(alignment: .leading) {
                    if selected == item.id, item.listener != nil, item.parent == nil { SelectionMark() }
                  }.contentShape(Rectangle())
                }.buttonStyle(.plain).focusable(false)
                  .modifier(PortRowPin(row: item.listener))
                  .contextMenu {
                    if let row = item.listener { ListenerActions(row: row) }
                  }
                  .id(item.id).accessibilityAddTraits(selected == item.id ? .isSelected : [])
              }
            }
          }.focusable().focusEffectDisabled()
            .onKeyPress("p") {
              store.display.fullProcess.toggle()
              return .handled
            }
            .onKeyPress("g") {
              store.display.grouped.toggle()
              return .handled
            }
            .onKeyPress("h") {
              store.display.showProtected.toggle()
              if store.display.showProtected || navigation.portFilter == .protected { navigation.portFilter = .all }
              return .handled
            }
            .onMoveCommand { dir in
              guard let index = list.firstIndex(where: { $0.id == selected }) else { return }
              let item = list[index]
              if dir == .left, let id = item.parent ?? (item.listener == nil ? item.id : nil) {
                store.groupExpansion[.ports, id] = false
                selected = id
                return
              }
              if dir == .right && item.listener == nil {
                store.groupExpansion[.ports, item.id] = true
                return
              }
              guard dir == .up || dir == .down else { return }
              let row = list[max(0, min(list.count - 1, index + (dir == .up ? -1 : 1)))]
              selected = row.id
              proxy.scrollTo(row.id)
            }
            .onChange(of: selected) { if let selected { proxy.scrollTo(selected) } }
        }
        .onKeyPress(.return) {
          if let item = list.first(where: { $0.id == selected }) { choose(item, wide: wide) }
          return .handled
        }
      }
    }.frame(
      maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
  }

  private func choose(_ item: ListenerItem, wide: Bool) {
    selected = item.id
    if item.listener == nil {
      store.groupExpansion[.ports, item.id].toggle()
    } else if !wide {
      showDetail = true
    }
  }

  private func listenerRow(_ row: Listener, child: Bool, columns: [Column], processWidth: CGFloat)
    -> some View
  {
    let t = row.target
    let appChild = child && row.applicationGroupID != nil
    let full = store.display.fullProcess
    return HStack(spacing: 6) {
      Text(":" + String(row.port)).font(Panel.port)
        .foregroundStyle(t.portStyle.ink).frame(
          width: Column.port.size, alignment: child ? .center : .leading
        )
      VStack(alignment: .leading, spacing: 1) {
        ListenerName(row: row, showPID: appChild)
        if !appChild || t.branch != nil {
          HStack(spacing: 4) {
            if t.branch != nil { Image(systemName: "arrow.triangle.branch") }
            Text(t.branch ?? "PID \(t.pid)").help(t.branch ?? "PID \(t.pid)")
          }.font(Panel.caption).foregroundStyle(Color.detail)
        }
        if (full || appChild) && !columns.contains(.process) {
          ProcessName(target: t, full: full).font(Panel.caption)
        }
      }.frame(maxWidth: .infinity, alignment: .leading)
      if columns.contains(.process) {
        ProcessName(target: t, full: full).font(Panel.detail).frame(width: processWidth, alignment: .leading)
      }
      if columns.contains(.rss) {
        Text(t.memory).font(Panel.detail).monospacedDigit().frame(width: Column.rss.size, alignment: .trailing)
      }
      StopColumn(memory: t.memory, compact: !columns.contains(.rss)) {
        Status(t: t)
      }.frame(width: Column.stop.size, alignment: .trailing)
    }.lineLimit(1).padding(.vertical, 4).frame(minHeight: Panel.row)
  }
}
