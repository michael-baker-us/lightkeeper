import SwiftUI

struct MenuPanel: View {
  @EnvironmentObject var store: Store
  @Environment(\.openWindow) var openWindow
  @State var expanded: String?
  private var section: SectionMode { store.navigation.section }
  private var search: Binding<String> {
    $store.navigation[dynamicMember: WorkspaceNavigation.search(section)]
  }
  @State private var searching = false
  @FocusState private var searchFocused: Bool
  @State private var measuredHeight: CGFloat?
  @State private var hovered: String?
  var body: some View {
    let navigation = store.navigation
    let bindings = $store.navigation
    let listeners = section == .ports ? store.rows : []
    let matches = Filter.all.matching(listeners, query: navigation.portQuery)
    let filter = navigation.portFilter
    let rows = filter == .all ? matches : matches.filter { filter.allows($0) }
    let list = rows.isEmpty ? [] : store.display.items(rows) { store.groupExpansion[.ports, $0] }
    VStack(spacing: 0) {
      HStack(spacing: 5) {
        Image(nsImage: LightkeeperMark.app).renderingMode(.original).accessibilityHidden(true)
        WorkspaceTabs(section: bindings.section)
        Spacer(minLength: 0)
        Button {
          searching = true
          DispatchQueue.main.async { searchFocused = true }
        } label: {
          Image(systemName: "magnifyingglass").panelIcon()
            .foregroundStyle(searching || !search.wrappedValue.isEmpty ? Color.brand : Color.detail)
        }.buttonStyle(.plain).keyboardShortcut("f")
          .accessibilityLabel("Search").help("Search (⌘F)")
        ViewButton(showing: bindings.showingView, scope: navigation.scope(for: section))
        Menu {
          SettingsLink { Text("Settings…") }.keyboardShortcut(",")
          Divider()
          Button("Quit Lightkeeper") { NSApp.terminate(nil) }.keyboardShortcut("q")
        } label: {
          Image(systemName: "ellipsis").panelIcon().foregroundStyle(Color.detail)
        }.menuStyle(.button).menuIndicator(.hidden).buttonStyle(.plain)
          .accessibilityLabel("More actions").help("Settings and Quit")
      }.padding(.horizontal, 12).padding(.top, 8)
      if searching || !search.wrappedValue.isEmpty { searchField }
      if section == .files {
        FileList(library: store.files, query: bindings.fileQuery, showingView: bindings.showingView,
          compact: true, filter: bindings.fileFilter)
      } else if section == .projects {
        WorkspaceList(query: bindings.projectQuery, compact: true, showingView: bindings.showingView,
          inspect: { row in
            store.revealPort(row)
            expanded = row.id
          }, expanded: bindings.selectedProject, filter: bindings.projectFilter)
      } else {
        ListenerToolbar(filter: bindings.portFilter, showingView: bindings.showingView,
          query: navigation.portQuery, matches: matches, items: list, compact: true)
        if listeners.isEmpty {
          Empty()
        } else if list.isEmpty {
          NoMatches(query: bindings.portQuery, filter: bindings.portFilter)
        } else {
          ScrollViewReader { proxy in
            ScrollView {
              VStack(spacing: 0) {
                ForEach(Array(list.enumerated()), id: \.element.id) { index, item in
                  if let row = item.listener {
                    listenerRow(row, child: item.parent != nil)
                      .padding(.horizontal, 4).padding(.vertical, 1).id(item.id)
                    if index + 1 < list.count && list[index + 1].listener != nil {
                      Divider().padding(.horizontal, 12)
                    }
                  } else {
                    Button {
                      store.groupExpansion[.ports, item.id].toggle()
                    } label: {
                      GroupRow(item: item, open: store.groupExpansion[.ports, item.id], menu: true)
                    }.buttonStyle(.plain).id(item.id)
                  }
                }
              }.onGeometryChange(for: CGFloat.self) { proxy in
                proxy.size.height.rounded(.up)
              } action: {
                measuredHeight = $0
              }
            }.frame(
              height: min(
                measuredHeight ?? CGFloat(list.count) * (Panel.row + 3) + (expanded == nil ? 0 : 68),
                max(180, min(540, (NSScreen.main?.visibleFrame.height ?? 740) - 235)))
            )
            .onChange(of: expanded) {
              if let expanded { DispatchQueue.main.async { proxy.scrollTo(expanded) } }
            }
            .onChange(of: measuredHeight) { before, after in
              if let expanded, let before, let after, after > before {
                DispatchQueue.main.async { proxy.scrollTo(expanded) }
              }
            }
          }
        }
      }
      Divider()
      if section == .files {
        FileFooter { openDesktop }
      } else {
        Health { openDesktop }
      }
    }.frame(width: 394).tint(.brand)
      .onAppear { store.visible("menu", true) }.onDisappear { store.visible("menu", false) }
      .onChange(of: section) {
        searching = false
        searchFocused = false
      }
      .onChange(of: list.map(\.id)) {
        if section == .ports, let expanded, !list.contains(where: { $0.id == expanded }) { self.expanded = nil }
      }
  }

  private var openDesktop: some View {
    Button {
      store.inspectionRequest = section == .ports ? expanded : nil
      openWindow(id: "desktop")
      NSApp.activate(ignoringOtherApps: true)
    } label: {
      HStack(spacing: 4) {
        Text(section != .ports || expanded == nil ? "Open Lightkeeper" : "Inspect port")
        Image(systemName: "arrow.up.right").font(Panel.chevron)
      }.font(Panel.control).frame(height: Panel.target).contentShape(Rectangle())
    }.buttonStyle(.plain).foregroundStyle(Color.brand).keyboardShortcut("o")
  }

  private func closeSearch() {
    search.wrappedValue = ""
    searching = false
    searchFocused = false
  }

  private var searchField: some View {
    HStack(spacing: 6) {
      Image(systemName: "magnifyingglass").font(Panel.control).foregroundStyle(Color.detail)
      TextField(section.searchPrompt, text: search)
        .textFieldStyle(.plain).font(Panel.detail).frame(height: Panel.target)
        .focused($searchFocused)
        .onExitCommand { closeSearch() }
        .accessibilityLabel("Search \(section.rawValue)")
      Button { closeSearch() } label: {
        Image(systemName: "xmark.circle.fill").panelIcon().foregroundStyle(Color.detail)
      }.buttonStyle(.plain).accessibilityLabel("Clear and close search")
    }.padding(.leading, 8).background(Panel.surface, in: Panel.shape)
      .padding(.horizontal, 12).padding(.top, 4)
  }

  private func listenerRow(_ row: Listener, child: Bool) -> some View {
    let t = row.target
    let open = expanded == row.id
    let appChild = child && row.applicationGroupID != nil
    let full = store.display.fullProcess
    return VStack(spacing: 0) {
      Button {
        searchFocused = false
        expanded = open ? nil : row.id
      } label: {
        MenuRowLabel(open: open) {
          Text(":" + String(row.port)).font(Panel.port)
            .foregroundStyle(t.portStyle.ink).frame(width: 49, alignment: .leading)
          VStack(alignment: .leading, spacing: 1) {
            ListenerName(row: row, showPID: appChild)
            if full {
              ProcessName(target: t, full: true).foregroundStyle(Color.detail).font(Panel.caption)
              if let branch = t.branch {
                Label(branch, systemImage: "arrow.triangle.branch").font(Panel.caption).foregroundStyle(
                  Color.detail)
              }
            } else {
              HStack(spacing: 4) {
                if !appChild && t.executable == t.owner {
                  Text(verbatim: "PID \(t.pid)")
                } else {
                  ProcessName(target: t, full: false)
                }
                if let branch = t.branch {
                  Text("·")
                  Image(systemName: "arrow.triangle.branch")
                  Text(branch)
                }
              }.foregroundStyle(Color.detail).font(Panel.caption)
            }
          }.frame(maxWidth: .infinity, alignment: .leading).lineLimit(1)
          StopColumn(memory: t.memory, compact: true) { Status(t: t) }.fixedSize()
        }.padding(.vertical, 4).frame(minHeight: Panel.row)
          .overlay(alignment: .leading) {
            if open && !child { SelectionMark() }
          }.contentShape(Rectangle())
      }.buttonStyle(.plain).background(
        open ? Color.brand.opacity(0.08) : hovered == row.id ? Color.primary.opacity(0.05) : .clear,
        in: Panel.shape
      )
      .modifier(PortRowPin(row: row, inset: 3))
      .contextMenu { ListenerActions(row: row) }
      .onHover { hovered = $0 ? row.id : nil }
      .accessibilityHint(open ? "Collapse details" : t.reason == nil ? "Show port actions" : "Show protection reason")
      if open {
        VStack(alignment: .leading, spacing: 6) {
          HStack(alignment: .firstTextBaseline, spacing: 8) {
            ProcessScope(target: t)
            Spacer(minLength: 0)
            AddressLinks(row: row).fixedSize()
          }
          ScheduleEditor(t, now: store.now, inlineStop: true).id(store.session)
        }.padding(.horizontal, 9).padding(.top, 5).padding(.bottom, 9)
      }
    }
  }
}

// Groups disclose on the left. Reserve the same trailing column for every menu row.
private struct MenuRowLabel<Content: View>: View {
  let open: Bool
  @ViewBuilder var content: Content

  var body: some View {
    HStack(spacing: 8) {
      content
      Image(systemName: open ? "chevron.up" : "chevron.down")
        .font(Panel.chevron).foregroundStyle(Color.detail)
        .frame(width: 10).accessibilityHidden(true)
    }.padding(.leading, 30).padding(.trailing, 8).contentShape(Rectangle())
  }
}
