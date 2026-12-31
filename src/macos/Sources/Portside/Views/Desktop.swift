import SwiftUI

enum Filter: String, CaseIterable {
  case all = "All"
  case timed = "Scheduled"
  case none = "No limit"
  case protected = "Protected"
  func allows(_ t: Target) -> Bool {
    switch self {
    case .all: return true
    case .timed: return t.schedule.deadline != nil
    case .none: return t.protectedReason == nil && t.schedule.mode == .none
    case .protected: return t.protectedReason != nil
    }
  }
}
struct Desktop: View {
  @EnvironmentObject var store: Store
  @State var selected: String?
  @State private var query = ""
  @State private var filter = Filter.all
  @State var openGroups = Set<String>()
  @State private var showDetail = false
  var body: some View {
    let rows = store.rows.filter { $0.matches(query) && filter.allows($0.target) }
    let list = store.display.items(rows, expanded: openGroups)
    let active =
      list.first { $0.id == selected }
      ?? list.first { item in
        selected != nil
          && (item.listener?.groupID == selected || item.members.contains { $0.id == selected })
      } ?? list.first
    VStack(spacing: 0) {
      GeometryReader { g in
        let wide = g.size.width >= 826
        HStack(spacing: 0) {
          if wide || !showDetail || active == nil {
            browser(
              list, count: rows.count, wide: wide, room: wide ? g.size.width - 333 : g.size.width)
          }
          if let active, wide || showDetail {
            Divider()
            VStack(alignment: .leading, spacing: 0) {
              if !wide {
                Button("‹  All listeners") { showDetail = false }.buttonStyle(.link).padding([
                  .top, .horizontal,
                ])
              }
              if let listener = active.listener {
                Inspector(row: listener).id(listener.id + String(store.session))
              } else {
                GroupInspector(item: active)
              }
            }.frame(width: wide ? 332 : nil).background(.primary.opacity(0.035))
          }
        }
      }
      Divider()
      Health()
    }.searchable(text: $query, prompt: "Port, repo or process")
      .onChange(of: store.display.hideProtected) {
        if store.display.hideProtected && filter == .protected { filter = .all }
      }
      .onChange(of: list.map(\.id), initial: true) { selected = active?.id }
      .onAppear { store.visible("desktop", true) }.onDisappear { store.visible("desktop", false) }
      .tint(.brand)
  }
  func browser(_ list: [ListenerItem], count: Int, wide: Bool, room: CGFloat) -> some View {
    let column = store.display.column
    let ascending = store.display.ascending
    let processWidth: CGFloat = store.display.fullProcess ? min(210, max(103, room - 492)) : 103
    let columns = Column.allCases.filter {
      !($0 == .rss && room < 570 || $0 == .process && room < 470)
    }
    return VStack(alignment: .leading, spacing: 9) {
      HStack(spacing: 3) {
        let filters = Filter.allCases.filter { !store.display.hideProtected || $0 != .protected }
        ForEach(filters, id: \.self) { f in
          Button {
            filter = f
          } label: {
            Text(f == .all && store.display.hideProtected ? "Unprotected" : f.rawValue)
              .font(.callout.weight(.medium))
              .foregroundStyle(filter == f ? Color.brand : Color.secondary)
              .padding(.horizontal, 10).padding(.vertical, 6).background(
                filter == f ? Color.brand.opacity(0.12) : Color.clear,
                in: RoundedRectangle(cornerRadius: 8))
          }.buttonStyle(.plain).accessibilityAddTraits(filter == f ? .isSelected : [])
        }
        Spacer()
        Text(String(count)).monospacedDigit().foregroundStyle(.secondary)
        ViewOptionsMenu().padding(.leading, 6)
      }.padding(.bottom, 5)
      HStack(spacing: 6) {
        ForEach(columns, id: \.self) { c in
          Button {
            store.display.sort(by: c)
          } label: {
            HStack(spacing: 4) {
              Text(c.rawValue)
              if column == c {
                Image(systemName: ascending ? "chevron.up" : "chevron.down").font(
                  .system(size: 9, weight: .bold))
              }
            }
          }.buttonStyle(.plain).frame(
            width: c == .process ? processWidth : c.size,
            alignment: c == .stop ? .trailing : .leading
          )
          .frame(maxWidth: c == .owner ? .infinity : nil, alignment: .leading)
        }
      }.font(.caption.weight(.medium)).foregroundStyle(.secondary).padding(.horizontal, 11)
      if store.rows.isEmpty {
        Empty()
        Spacer()
      } else if list.isEmpty {
        ContentUnavailableView.search(text: query)
      } else {
        ScrollViewReader { proxy in
          ScrollView {
            LazyVStack(spacing: 2) {
              ForEach(list) { item in
                Button {
                  choose(item, wide: wide)
                } label: {
                  Group {
                    if let row = item.listener {
                      listenerRow(
                        row, child: item.parent != nil, columns: columns, processWidth: processWidth
                      )
                    } else {
                      GroupRow(
                        item: item, open: openGroups.contains(item.id),
                        compact: !columns.contains(.rss))
                    }
                  }
                  .foregroundStyle(selected == item.id ? Color.brand : Color.primary)
                  .padding(.horizontal, 9)
                  .background(
                    selected == item.id ? Color.brand.opacity(0.12) : Color.clear,
                    in: RoundedRectangle(cornerRadius: 9)
                  ).contentShape(Rectangle())
                }.buttonStyle(.plain).focusable(false)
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
              store.display.hideProtected.toggle()
              return .handled
            }
            .onMoveCommand { dir in
              guard let index = list.firstIndex(where: { $0.id == selected }) else { return }
              let item = list[index]
              if dir == .left, let id = item.parent ?? (item.listener == nil ? item.id : nil) {
                openGroups.remove(id)
                selected = id
                return
              }
              if dir == .right && item.listener == nil {
                openGroups.insert(item.id)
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
    }.padding(.horizontal, 14).padding(.top, 16).frame(
      maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
  }

  private func choose(_ item: ListenerItem, wide: Bool) {
    selected = item.id
    if item.listener == nil {
      if !openGroups.insert(item.id).inserted { openGroups.remove(item.id) }
    } else if !wide {
      showDetail = true
    }
  }

  private func listenerRow(_ row: Listener, child: Bool, columns: [Column], processWidth: CGFloat)
    -> some View
  {
    let t = row.target
    let full = store.display.fullProcess
    return HStack(spacing: 6) {
      Text(":" + String(row.port)).monospaced().frame(
        width: 64, alignment: child ? .center : .leading
      )
      .overlay(alignment: .leading) {
        if child { Rectangle().fill(Color.brand.opacity(0.4)).frame(width: 2, height: 32) }
      }
      VStack(alignment: .leading, spacing: 4) {
        Text(t.owner).fontWeight(.semibold)
        HStack(spacing: 4) {
          if t.branch != nil { Image(systemName: "arrow.triangle.branch") }
          Text(t.branch ?? "PID \(t.pid)")
        }.font(.caption).opacity(0.75)
        if full && !columns.contains(.process) {
          ProcessName(target: t, full: true).font(.callout)
        }
      }.frame(maxWidth: .infinity, alignment: .leading)
      if columns.contains(.process) {
        ProcessName(target: t, full: full).frame(width: processWidth, alignment: .leading)
      }
      if columns.contains(.rss) {
        Text(t.memory).monospacedDigit().frame(width: 78, alignment: .leading)
      }
      TimelineView(.periodic(from: .now, by: 1)) { _ in Status(t: t, now: store.now) }
        .frame(width: 100, alignment: .trailing)
    }.lineLimit(1).padding(.vertical, 6).frame(minHeight: 52)
  }
}
