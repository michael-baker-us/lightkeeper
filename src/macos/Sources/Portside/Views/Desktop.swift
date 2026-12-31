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
enum Column: String, CaseIterable {
  case port = "Port"
  case owner = "Owner"
  case process = "Process"
  case rss = "Memory"
  case stop = "Stops"
  func before(_ a: Listener, _ b: Listener) -> Bool {
    let t = a.target
    let u = b.target
    switch self {
    case .port: return (a.port, a.id) < (b.port, b.id)
    case .owner: return (t.owner.lowercased(), a.id) < (u.owner.lowercased(), b.id)
    case .process: return (t.executable ?? "", a.id) < (u.executable ?? "", b.id)
    case .rss: return (t.rssBytes ?? 0, a.id) < (u.rssBytes ?? 0, b.id)
    case .stop:
      return (t.schedule.deadline ?? .distantFuture, a.id) < (
        u.schedule.deadline ?? .distantFuture, b.id
      )
    }
  }
  var size: CGFloat? {
    switch self {
    case .port: return 64
    case .owner: return nil
    case .process: return 103
    case .rss: return 78
    case .stop: return 100
    }
  }
}
struct Desktop: View {
  @EnvironmentObject var store: Store
  @State var selected: String?
  @State private var query = ""
  @State private var filter = Filter.all
  @State private var column = Column.port
  @State private var ascending = true
  @State private var showDetail = false
  var rows: [Listener] {
    store.rows.filter { $0.matches(query) && filter.allows($0.target) }.sorted {
      ascending ? column.before($0, $1) : column.before($1, $0)
    }
  }
  var body: some View {
    let list = rows
    let active = list.first(where: { $0.id == selected }) ?? list.first
    VStack(spacing: 0) {
      GeometryReader { g in
        let wide = g.size.width >= 826
        HStack(spacing: 0) {
          if wide || !showDetail || active == nil {
            browser(list, wide: wide, room: wide ? g.size.width - 333 : g.size.width)
          }
          if let active, wide || showDetail {
            Divider()
            VStack(alignment: .leading, spacing: 0) {
              if !wide {
                Button("‹  All listeners") { showDetail = false }.buttonStyle(.link).padding([
                  .top, .horizontal,
                ])
              }
              Inspector(row: active).id(active.id + String(store.session))
            }.frame(width: wide ? 332 : nil).background(.primary.opacity(0.035))
          }
        }
      }
      Divider()
      Health()
    }.searchable(text: $query, prompt: "Port, repo or process")
      .onChange(of: list.map(\.id), initial: true) { selected = active?.id }
      .onAppear { store.visible("desktop", true) }.onDisappear { store.visible("desktop", false) }
      .tint(.brand)
  }
  func browser(_ list: [Listener], wide: Bool, room: CGFloat) -> some View {
    let columns = Column.allCases.filter {
      !($0 == .rss && room < 570 || $0 == .process && room < 470)
    }
    return VStack(alignment: .leading, spacing: 9) {
      HStack(spacing: 3) {
        ForEach(Filter.allCases, id: \.self) { f in
          Button {
            filter = f
          } label: {
            Text(f.rawValue).font(.callout.weight(.medium)).foregroundStyle(
              filter == f ? Color.brand : Color.secondary
            )
            .padding(.horizontal, 10).padding(.vertical, 6).background(
              filter == f ? Color.brand.opacity(0.12) : Color.clear,
              in: RoundedRectangle(cornerRadius: 8))
          }.buttonStyle(.plain).accessibilityAddTraits(filter == f ? .isSelected : [])
        }
        Spacer()
        Text(String(list.count)).monospacedDigit().foregroundStyle(.secondary)
      }.padding(.bottom, 5)
      HStack(spacing: 6) {
        ForEach(columns, id: \.self) { c in
          Button {
            if column == c {
              ascending.toggle()
            } else {
              column = c
              ascending = c != .rss
            }
          } label: {
            HStack(spacing: 4) {
              Text(c.rawValue)
              if column == c {
                Image(systemName: ascending ? "chevron.up" : "chevron.down").font(
                  .system(size: 9, weight: .bold))
              }
            }
          }.buttonStyle(.plain).frame(width: c.size, alignment: c == .stop ? .trailing : .leading)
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
              ForEach(list) { row in
                let t = row.target
                HStack(spacing: 6) {
                  Text(":" + String(row.port)).monospaced().frame(width: 64, alignment: .leading)
                  VStack(alignment: .leading, spacing: 4) {
                    Text(t.owner).fontWeight(.semibold)
                    HStack(spacing: 4) {
                      if t.branch != nil { Image(systemName: "arrow.triangle.branch") }
                      Text(t.branch ?? "PID \(t.pid)")
                    }.font(.caption).opacity(0.75)
                  }.frame(maxWidth: .infinity, alignment: .leading)
                  if columns.contains(.process) {
                    Text(t.executable ?? "—").frame(width: 103, alignment: .leading)
                  }
                  if columns.contains(.rss) {
                    Text(t.memory).monospacedDigit().frame(width: 78, alignment: .leading)
                  }
                  TimelineView(.periodic(from: .now, by: 1)) { _ in Status(t: t, now: store.now) }
                    .frame(width: 100, alignment: .trailing)
                }.foregroundStyle(selected == row.id ? Color.brand : Color.primary).lineLimit(1)
                  .frame(height: 52).padding(.horizontal, 9)
                  .background(
                    selected == row.id ? Color.brand.opacity(0.12) : Color.clear,
                    in: RoundedRectangle(cornerRadius: 9)
                  )
                  .contentShape(Rectangle()).onTapGesture {
                    selected = row.id
                    if !wide { showDetail = true }
                  }
                  .id(row.id).accessibilityElement(children: .combine).accessibilityAddTraits(
                    selected == row.id ? [.isSelected, .isButton] : .isButton
                  ).accessibilityAction {
                    selected = row.id
                    if !wide { showDetail = true }
                  }
              }
            }
          }.focusable().focusEffectDisabled()
            .onMoveCommand { dir in
              guard dir == .up || dir == .down,
                let index = list.firstIndex(where: { $0.id == selected })
              else { return }
              let row = list[max(0, min(list.count - 1, index + (dir == .up ? -1 : 1)))]
              selected = row.id
              proxy.scrollTo(row.id)
            }
            .onChange(of: selected) { if let selected { proxy.scrollTo(selected) } }
        }
        .onKeyPress(.return) {
          if !wide { showDetail = true }
          return .handled
        }
      }
    }.padding(.horizontal, 14).padding(.top, 16).frame(
      maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
  }
}
