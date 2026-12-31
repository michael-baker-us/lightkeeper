import SwiftUI

struct MenuPanel: View {
  @EnvironmentObject var store: Store
  @Environment(\.openWindow) var openWindow
  @State var expanded: String?
  @State var openGroups = Set<String>()
  @State var filter = Filter.all
  @State var query = ""
  @State private var measuredHeight: CGFloat?
  @State private var hovered: String?
  var body: some View {
    let listeners = store.rows
    let rows = filter.matching(listeners, query: query)
    let list = store.display.items(rows, expanded: openGroups)
    VStack(spacing: 0) {
      HStack(spacing: 7) {
        Image(systemName: "circle.lefthalf.filled").font(Panel.heading).foregroundStyle(.white).frame(
          width: Panel.controlHeight, height: Panel.controlHeight
        ).background(
          LinearGradient(
            colors: [.purple.opacity(0.7), .action, .indigo], startPoint: .topLeading,
            endPoint: .bottomTrailing), in: Panel.shape)
        Text("Portside").font(Panel.title).fixedSize()
        let count = Set(listeners.map(\.port)).count
        ViewThatFits(in: .horizontal) {
          if filter != .all || !query.isEmpty {
            let matches = Set(rows.map(\.port)).count
            Text("\(matches) of \(count) port\(count == 1 ? "" : "s")")
            Text("\(matches)/\(count)").accessibilityLabel("\(matches) of \(count) ports")
          } else {
            Text("\(count) port\(count == 1 ? "" : "s")")
          }
        }.foregroundStyle(Color.detail).font(Panel.caption).monospacedDigit().lineLimit(1)
        Spacer(minLength: 0)
        ProtectedVisibility(filter: $filter)
        ViewOptionsMenu()
      }.padding(.horizontal, 12).padding(.top, 8).padding(.bottom, 4)
      controls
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
                      GroupRow(item: item, open: openGroups.contains(item.id), compact: true)
                        .padding(.horizontal, 9)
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
              measuredHeight ?? CGFloat(list.count) * (Panel.row + 3) + (expanded == nil ? 0 : 150),
              max(180, min(540, (NSScreen.main?.visibleFrame.height ?? 740) - 210)))
          )
          .onChange(of: expanded) {
            if let expanded { DispatchQueue.main.async { proxy.scrollTo(expanded) } }
          }
        }
      }
      Divider()
      Health {
        Button {
          openWindow(id: "desktop")
          NSApp.activate(ignoringOtherApps: true)
        } label: {
          Text("Open Portside").font(Panel.control).frame(height: Panel.target).contentShape(Rectangle())
        }.buttonStyle(.plain).foregroundStyle(Color.brand).keyboardShortcut("o")
        SettingsLink { Image(systemName: "gearshape").panelIcon() }
          .buttonStyle(.plain).help("Settings")
          .accessibilityLabel("Settings")
        Button {
          NSApp.terminate(nil)
        } label: {
          Image(systemName: "power").panelIcon()
        }.buttonStyle(.plain).keyboardShortcut("q").help(
          "Quit Portside. Scheduled stops stay active."
        ).accessibilityLabel("Quit Portside")
      }
    }.frame(width: 394).tint(.brand)
      .onAppear { store.visible("menu", true) }.onDisappear { store.visible("menu", false) }
      .onChange(of: list.map(\.id)) {
        if let expanded, !list.contains(where: { $0.id == expanded }) { self.expanded = nil }
      }
  }

  private var controls: some View {
    VStack(spacing: 2) {
      HStack(spacing: 6) {
        HStack(spacing: 6) {
          Image(systemName: "magnifyingglass").font(Panel.control).foregroundStyle(Color.detail)
          TextField("Port, repo or process", text: $query)
            .textFieldStyle(.plain).font(Panel.detail).frame(height: Panel.target)
            .accessibilityLabel("Search listeners")
          if !query.isEmpty {
            Button { query = "" } label: {
              Image(systemName: "xmark.circle.fill").panelIcon().foregroundStyle(Color.detail)
            }.buttonStyle(.plain).accessibilityLabel("Clear search")
          }
        }
        .padding(.leading, 8).padding(.trailing, query.isEmpty ? 8 : 0)
        .background { Panel.shape.fill(Panel.surface).frame(height: Panel.controlHeight) }
        let grouped = store.display.grouped
        Button { store.display.grouped.toggle() } label: {
          HStack(spacing: 4) {
            Image(systemName: grouped ? "folder.fill" : "folder")
            Text(grouped ? "Grouped" : "Group")
          }
          .foregroundStyle(grouped ? Color.brand : Color.primary)
          .panelControl(width: 78, fill: grouped ? Color.brand.opacity(0.12) : Panel.surface)
        }.buttonStyle(.plain).help("Group by Repository")
          .accessibilityLabel("Group by Repository")
          .accessibilityAddTraits(grouped ? .isSelected : [])
      }
      HStack(spacing: 4) {
        ListenerFilters(filter: $filter)
        Spacer(minLength: 0)
        SortControls()
      }
    }.padding(.horizontal, 12).padding(.bottom, 5)
  }

  private func listenerRow(_ row: Listener, child: Bool) -> some View {
    let t = row.target
    let open = expanded == row.id
    let full = store.display.fullProcess
    return VStack(spacing: 0) {
      Button {
        expanded = open ? nil : row.id
      } label: {
        HStack(spacing: 8) {
          Text(":" + String(row.port)).font(Panel.port)
            .foregroundStyle(t.portStyle.ink).frame(width: 49, alignment: .leading)
          VStack(alignment: .leading, spacing: 1) {
            Text(t.owner).font(Panel.heading).help(t.owner)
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
          Image(systemName: open ? "chevron.up" : "chevron.down").font(Panel.chevron)
            .foregroundStyle(Color.detail)
        }.padding(.horizontal, 8).padding(.vertical, 4).frame(minHeight: Panel.row)
          .overlay(alignment: .leading) {
            if open { SelectionMark() }
            else if child { Rectangle().fill(Color.brand.opacity(0.4)).frame(width: 2) }
          }.contentShape(Rectangle())
      }.buttonStyle(.plain).background(
        open ? Color.brand.opacity(0.08) : hovered == row.id ? Color.primary.opacity(0.05) : .clear,
        in: Panel.shape
      )
      .onHover { hovered = $0 ? row.id : nil }
      .accessibilityHint(open ? "Collapse details" : t.reason == nil ? "Edit schedule" : "Show protection reason")
      if open {
        ScheduleEditor(t, now: store.now) { expanded = nil }.id(store.session)
          .padding(.horizontal, 9).padding(.top, 5).padding(.bottom, 9)
      }
    }
  }
}
