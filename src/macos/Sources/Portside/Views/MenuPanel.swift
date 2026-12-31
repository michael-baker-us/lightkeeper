import SwiftUI

struct MenuPanel: View {
  @EnvironmentObject var store: Store
  @Environment(\.openWindow) var openWindow
  @State var section = SectionMode.ports
  @State var expanded: String?
  @State var openGroups = Set<String>()
  @State var filter = Filter.all
  @State var query = ""
  @State var showingView = false
  @State var showingProjectView = false
  @State private var searching = false
  @FocusState private var searchFocused: Bool
  @State private var measuredHeight: CGFloat?
  @State private var hovered: String?
  var body: some View {
    let listeners = store.rows
    let rows = filter.matching(listeners, query: query)
    let list = store.display.items(rows, expanded: openGroups)
    VStack(spacing: 0) {
      HStack(spacing: 7) {
        Image(nsImage: PortsideMark.anchor).renderingMode(.template).resizable()
          .frame(width: 16, height: 16).foregroundStyle(.white)
          .frame(width: Panel.controlHeight, height: Panel.controlHeight)
          .background(
            LinearGradient(colors: [.purple, .action, .indigo], startPoint: .topLeading,
              endPoint: .bottomTrailing), in: Panel.shape)
          .accessibilityHidden(true)
        WorkspaceTabs(section: $section)
        Spacer(minLength: 0)
        Button {
          searching = true
          DispatchQueue.main.async { searchFocused = true }
        } label: {
          Image(systemName: "magnifyingglass").panelIcon()
            .foregroundStyle(searching || !query.isEmpty ? Color.brand : Color.detail)
        }.buttonStyle(.plain).keyboardShortcut("f")
          .accessibilityLabel("Search").help("Search (⌘F)")
        if section == .ports { ViewButton(showing: $showingView) }
        if section == .projects { ViewButton(showing: $showingProjectView, projects: true) }
        Menu {
          SettingsLink { Text("Settings…") }.keyboardShortcut(",")
          Divider()
          Button("Quit Portside") { NSApp.terminate(nil) }.keyboardShortcut("q")
        } label: {
          Image(systemName: "ellipsis").panelIcon().foregroundStyle(Color.detail)
        }.menuStyle(.button).menuIndicator(.hidden).buttonStyle(.plain)
          .accessibilityLabel("More actions").help("Settings and Quit")
      }.padding(.horizontal, 12).padding(.top, 8)
      if searching || !query.isEmpty { searchField }
      if section != .ports {
        WorkspaceList(query: query, compact: true, menuOptions: showingProjectView) { row in
          query = ""
          filter = .all
          openGroups.insert(row.groupID)
          expanded = row.id
          section = .ports
        }
      } else {
        if showingView { ViewOptions().padding(.horizontal, 14).padding(.top, 2) }
        HStack(spacing: 6) {
          ListenerFilters(filter: $filter)
          Spacer(minLength: 0)
          ProtectedVisibility(filter: $filter)
        }.padding(.leading, 8).padding(.trailing, 14).padding(.top, showingView ? 3 : 5)
        Divider()
        if listeners.isEmpty {
          Empty()
        } else if list.isEmpty {
          NoMatches(query: $query, filter: $filter)
        } else {
          ScrollViewReader { proxy in
            ScrollView {
              VStack(spacing: 0) {
                ForEach(list) { item in
                  Group {
                    if let row = item.listener {
                      listenerRow(row, child: item.parent != nil)
                    } else {
                      Button {
                        if !openGroups.insert(item.id).inserted { openGroups.remove(item.id) }
                      } label: {
                        MenuRowLabel {
                          GroupRow(item: item, open: openGroups.contains(item.id), compact: true)
                        }
                      }.buttonStyle(.plain)
                    }
                  }.padding(.horizontal, 4).padding(.vertical, 1).id(item.id)
                  if item.id != list.last?.id { Divider().padding(.horizontal, 12) }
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
      Health {
        Button {
          store.desktopSection = section
          store.inspectionRequest = section == .ports ? expanded : nil
          openWindow(id: "desktop")
          NSApp.activate(ignoringOtherApps: true)
        } label: {
          HStack(spacing: 4) {
            Text(section != .ports || expanded == nil ? "Open Portside" : "Inspect port")
            Image(systemName: "arrow.up.right").font(Panel.chevron)
          }.font(Panel.control).frame(height: Panel.target).contentShape(Rectangle())
        }.buttonStyle(.plain).foregroundStyle(Color.brand).keyboardShortcut("o")
      }
    }.frame(width: 394).tint(.brand)
      .onAppear { store.visible("menu", true) }.onDisappear { store.visible("menu", false) }
      .onChange(of: list.map(\.id)) {
        if let expanded, !list.contains(where: { $0.id == expanded }) { self.expanded = nil }
      }
  }

  private func closeSearch() {
    query = ""
    searching = false
    searchFocused = false
  }

  private var searchField: some View {
    HStack(spacing: 6) {
      Image(systemName: "magnifyingglass").font(Panel.control).foregroundStyle(Color.detail)
      TextField(section == .ports ? "Port, repo or process" : "Project, branch or port", text: $query)
        .textFieldStyle(.plain).font(Panel.detail).frame(height: Panel.target)
        .focused($searchFocused)
        .onExitCommand { closeSearch() }
        .accessibilityLabel("Search listeners")
      Button { closeSearch() } label: {
        Image(systemName: "xmark.circle.fill").panelIcon().foregroundStyle(Color.detail)
      }.buttonStyle(.plain).accessibilityLabel("Clear and close search")
    }.padding(.leading, 8).background(Panel.surface, in: Panel.shape)
      .padding(.horizontal, 12).padding(.top, 4)
  }

  private func listenerRow(_ row: Listener, child: Bool) -> some View {
    let t = row.target
    let open = expanded == row.id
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
            ListenerName(row: row)
            if full {
              ProcessName(target: t, full: true).foregroundStyle(Color.detail).font(Panel.caption)
              if let branch = t.branch {
                Label(branch, systemImage: "arrow.triangle.branch").font(Panel.caption).foregroundStyle(
                  Color.detail)
              }
            } else {
              HStack(spacing: 4) {
                if t.executable == t.owner {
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
            if open { SelectionMark() }
            else if child { Rectangle().fill(Color.brand.opacity(0.4)).frame(width: 2) }
          }.contentShape(Rectangle())
      }.buttonStyle(.plain).background(
        open ? Color.brand.opacity(0.08) : hovered == row.id ? Color.primary.opacity(0.05) : .clear,
        in: Panel.shape
      )
      .contextMenu { ListenerActions(row: row) }
      .onHover { hovered = $0 ? row.id : nil }
      .accessibilityHint(open ? "Collapse details" : t.reason == nil ? "Show port actions" : "Show protection reason")
      if open {
        ScheduleEditor(t, now: store.now).id(store.session)
          .padding(.horizontal, 9).padding(.top, 5).padding(.bottom, 9)
      }
    }
  }
}

// Groups disclose on the left. Reserve the same trailing column for every menu row.
private struct MenuRowLabel<Content: View>: View {
  var open: Bool? = nil
  @ViewBuilder var content: Content

  var body: some View {
    HStack(spacing: 8) {
      content
      Image(systemName: open == true ? "chevron.up" : "chevron.down")
        .font(Panel.chevron).foregroundStyle(Color.detail)
        .frame(width: 10).opacity(open == nil ? 0 : 1).accessibilityHidden(true)
    }.padding(.horizontal, 8).contentShape(Rectangle())
  }
}
