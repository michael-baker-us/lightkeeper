import SwiftUI

struct MenuPanel: View {
  @EnvironmentObject var store: Store
  @Environment(\.openWindow) var openWindow
  @State var expanded: String?
  @State var openGroups = Set<String>()
  @State private var measuredHeight: CGFloat?
  @State private var hovered: String?
  var body: some View {
    let list = store.display.items(store.rows, expanded: openGroups)
    VStack(spacing: 0) {
      HStack {
        Image(systemName: "circle.lefthalf.filled").font(.title3).foregroundStyle(.white).frame(
          width: 28, height: 28
        ).background(
          LinearGradient(
            colors: [.purple.opacity(0.7), .action, .indigo], startPoint: .topLeading,
            endPoint: .bottomTrailing), in: RoundedRectangle(cornerRadius: 8))
        Text("Portside").font(.system(size: 16, weight: .semibold))
        Spacer()
        let count = store.portCount ?? 0
        let kind = store.display.hideProtected ? "unprotected" : "listening"
        Text("\(count) \(kind) port\(count == 1 ? "" : "s")")
          .foregroundStyle(.secondary).font(.callout)
        ViewOptionsMenu()
      }.padding(.horizontal, 15).padding(.vertical, 12)
      Divider()
      if list.isEmpty {
        Empty()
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
                }.padding(.horizontal, 6).padding(.vertical, 3).id(item.id)
                Divider()
              }
            }.onGeometryChange(for: CGFloat.self) { proxy in
              proxy.size.height.rounded(.up)
            } action: {
              measuredHeight = $0
            }
          }.frame(
            height: min(
              measuredHeight ?? CGFloat(list.count * 57 + (expanded == nil ? 0 : 183)),
              max(180, min(540, (NSScreen.main?.visibleFrame.height ?? 740) - 220)))
          )
          .onChange(of: expanded) {
            if let expanded { DispatchQueue.main.async { proxy.scrollTo(expanded) } }
          }
        }
      }
      Health()
      Divider()
      HStack {
        Button("Open Portside") {
          openWindow(id: "desktop")
          NSApp.activate(ignoringOtherApps: true)
        }.buttonStyle(.plain).foregroundStyle(Color.brand).keyboardShortcut("o")
        Spacer()
        SettingsLink { Image(systemName: "gearshape") }.buttonStyle(.plain).help("Settings")
          .accessibilityLabel("Settings")
        Button {
          NSApp.terminate(nil)
        } label: {
          Image(systemName: "power")
        }.buttonStyle(.plain).keyboardShortcut("q").help(
          "Quit Portside. Scheduled stops stay active."
        ).accessibilityLabel("Quit Portside")
      }.padding(.horizontal, 15).padding(.vertical, 10)
    }.frame(width: 394).tint(.brand)
      .onAppear { store.visible("menu", true) }.onDisappear { store.visible("menu", false) }
      .onChange(of: list.map(\.id)) {
        if let expanded, !list.contains(where: { $0.id == expanded }) { self.expanded = nil }
      }
  }

  private func listenerRow(_ row: Listener, child: Bool) -> some View {
    let t = row.target
    let open = expanded == row.id
    let full = store.display.fullProcess
    return VStack(spacing: 0) {
      Button {
        expanded = open ? nil : row.id
      } label: {
        HStack(spacing: 9) {
          Text(":" + String(row.port)).font(.system(.body, design: .monospaced, weight: .medium))
            .frame(width: 49, alignment: .leading)
          VStack(alignment: .leading, spacing: 3) {
            Text(t.owner).fontWeight(.semibold)
            if full {
              ProcessName(target: t, full: true).foregroundStyle(.secondary).font(.callout)
              if let branch = t.branch {
                Label(branch, systemImage: "arrow.triangle.branch").font(.caption).foregroundStyle(
                  .secondary)
              }
            } else {
              HStack(spacing: 4) {
                ProcessName(target: t, full: false)
                if let branch = t.branch {
                  Text("·")
                  Image(systemName: "arrow.triangle.branch")
                  Text(branch)
                }
              }.foregroundStyle(.secondary).font(.callout)
            }
          }.frame(maxWidth: .infinity, alignment: .leading).lineLimit(1)
          TimelineView(.periodic(from: .now, by: 1)) { _ in Status(t: t, now: store.now) }
          Image(systemName: open ? "chevron.up" : "chevron.down").font(.caption)
            .foregroundStyle(.tertiary)
        }.padding(.horizontal, 9).padding(.vertical, 6).frame(minHeight: 50)
          .overlay(alignment: .leading) {
            if child { Rectangle().fill(Color.brand.opacity(0.4)).frame(width: 2) }
          }.contentShape(Rectangle())
      }.buttonStyle(.plain).background(
        hovered == row.id ? Color.primary.opacity(0.05) : .clear,
        in: RoundedRectangle(cornerRadius: 8)
      )
      .onHover { hovered = $0 ? row.id : nil }
      .accessibilityHint(open ? "Collapse schedule" : "Edit schedule")
      if open {
        ScheduleEditor(t, now: store.now) { expanded = nil }.id(store.session).padding(9)
      }
    }
  }
}
