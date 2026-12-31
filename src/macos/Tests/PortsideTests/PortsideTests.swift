import SwiftUI
import XCTest

@testable import Portside

final class PortsideTests: XCTestCase {
  private func multiPortSnapshot() throws -> Snapshot {
    let s = try Snapshot.example()
    let t = s.rows[1].target
    let worker = Target(
      id: "worker", revision: 1, pid: 8442, owner: "Snowshift",
      executable: "snowshift-background-worker-service", command: nil, cwd: nil,
      projectRoot: t.projectRoot, branch: t.branch, startedAt: t.startedAt, rssBytes: 96 << 20,
      protectedReason: nil,
      endpoints: [4100, 4101].map { Endpoint(address: "127.0.0.1", port: $0) },
      web: nil, schedule: Schedule(mode: .none))
    return Snapshot(
      schema: 1, source: "demo", sequence: 1, capturedAt: s.capturedAt,
      partial: false, targets: s.targets + [worker], notice: nil)
  }

  func testBindingsAndQuickActions() throws {
    for address in ["127.0.0.1", "127.0.0.2", "::1", "::ffff:127.0.0.1"] {
      XCTAssertFalse(Endpoint(address: address, port: 80).networkBound, address)
    }
    for address in ["0.0.0.0", "::", "192.168.1.4", "fe80::1%en0", "::ffff:192.168.1.4"] {
      XCTAssertTrue(Endpoint(address: address, port: 80).networkBound, address)
    }
    let data = Data("""
      {"id":"fixture","revision":1,"pid":123,"owner":"server","web":true,
       "schedule":{"mode":"none"},"endpoints":[
        {"address":"127.0.0.1","port":4100},{"address":"::","port":4100},
        {"address":"::1","port":4101},{"address":"192.168.1.4","port":4102},
        {"address":"::","port":4103},{"address":"0.0.0.0","port":4104}]}
      """.utf8)
    let target = try Snapshot.decoder().decode(Target.self, from: data)
    func row(_ port: Int) -> Listener { Listener(target: target, port: port) }
    XCTAssertTrue(row(4100).networkBound)
    XCTAssertFalse(row(4101).networkBound)
    XCTAssertEqual(row(4100).copyAddress, "http://127.0.0.1:4100/")
    XCTAssertEqual(row(4101).copyAddress, "http://[::1]:4101/")
    XCTAssertNil(row(4102).url)
    XCTAssertEqual(row(4102).copyAddress, "192.168.1.4:4102")
    XCTAssertEqual(row(4103).url?.absoluteString, "http://[::1]:4103/")
    XCTAssertEqual(row(4104).url?.absoluteString, "http://127.0.0.1:4104/")
    XCTAssertNil(row(4105).copyAddress)
    let database = try XCTUnwrap(Snapshot.example().rows.first { $0.port == 5432 })
    XCTAssertNil(database.url)
    XCTAssertEqual(database.copyAddress, "127.0.0.1:5432")
  }

  func testDisplayOptions() throws {
    let s = try multiPortSnapshot()
    var options = DisplayOptions()
    let flat = options.items(s.rows, expanded: [])
    XCTAssertEqual(flat.map(\.id), s.rows.map(\.id))
    options.fullProcess = true
    XCTAssertEqual(options.items(s.rows, expanded: []).map(\.id), flat.map(\.id))
    options.grouped = true
    let collapsed = options.items(s.rows, expanded: [])
    let group = try XCTUnwrap(collapsed.first { $0.listener == nil })
    XCTAssertEqual(collapsed.count, 6)
    XCTAssertEqual(group.owner, "Snowshift")
    XCTAssertEqual(group.ports, [4100, 4101, 5173])
    XCTAssertEqual(group.processes, 2)
    XCTAssertEqual(group.memory, "438 MiB")
    XCTAssertEqual(group.timed, 1)
    XCTAssertEqual(group.next?.caption(s.capturedAt), "18m left")
    options.column = .rss
    options.ascending = false
    XCTAssertEqual(options.items(s.rows, expanded: []).first?.id, group.id)
    options.column = .stop
    options.ascending = true
    let expanded = options.items(s.rows, expanded: [group.id])
    XCTAssertEqual(expanded.first?.id, group.id)
    XCTAssertEqual(
      expanded.filter { $0.parent == group.id }.compactMap { $0.listener?.port },
      [5173, 4100, 4101])
    let match = options.items(s.rows.filter { $0.matches("4101") }, expanded: [])
    XCTAssertEqual(match.first?.listener?.target.executable, "snowshift-background-worker-service")
    XCTAssertEqual(
      options.items(s.rows.filter { $0.matches("worker") }, expanded: []).first?.processes, 1)
  }

  func testSortFieldAndDirectionAreIndependent() throws {
    let rows = try Snapshot.example().rows
    var display = DisplayOptions()
    display.selectHeader(.rss)
    XCTAssertTrue(display.ascending)
    XCTAssertEqual(display.items(rows, expanded: []).first?.listener?.port, 7000)
    display.selectHeader(.rss)
    XCTAssertFalse(display.ascending)
    XCTAssertEqual(display.column, .rss)
    XCTAssertEqual(display.items(rows, expanded: []).first?.listener?.port, 5174)
    display.selectHeader(.port)
    XCTAssertFalse(display.ascending)
    XCTAssertEqual(display.items(rows, expanded: []).first?.listener?.port, 8080)
    for column in Column.allCases {
      display.column = column
      let descending = display.items(rows, expanded: []).map(\.id)
      display.ascending.toggle()
      XCTAssertEqual(display.column, column)
      XCTAssertEqual(display.items(rows, expanded: []).map(\.id), descending.reversed())
      display.ascending = false
    }
  }

  func testMenuFiltersBeforeGroupingAndSorting() throws {
    let rows = try multiPortSnapshot().rows
    let options = DisplayOptions(grouped: true, column: .port, ascending: false)
    let scheduled = Filter.timed.matching(rows, query: " SNOW ")
    let single = options.items(scheduled, expanded: [])
    XCTAssertEqual(single.count, 1)
    XCTAssertEqual(single.first?.listener?.port, 5173)
    let workers = Filter.none.matching(rows, query: "worker")
    let header = try XCTUnwrap(options.items(workers, expanded: []).first)
    XCTAssertEqual(header.ports, [4100, 4101])
    XCTAssertEqual(header.memory, "96 MiB")
    let expanded = options.items(workers, expanded: [header.id])
    XCTAssertEqual(expanded.compactMap { $0.listener?.port }, [4101, 4100])
    XCTAssertEqual(Filter.protected.matching(rows, query: "").map(\.port), [5432, 7000])
    XCTAssertTrue(Filter.protected.matching(rows, query: "5173").isEmpty)
    XCTAssertEqual(Filter.all.matching(rows, query: "8442").count, 2)
    XCTAssertEqual(Filter.all.matching(rows, query: "").count, rows.count)
  }

  @MainActor func testHideProtected() throws {
    var snapshot = try Snapshot.example()
    let store = Store(preview: snapshot)
    XCTAssertFalse(store.display.showProtected)
    XCTAssertEqual(store.protectedPortCount, 2)
    XCTAssertEqual(store.portCount, 4)
    XCTAssertEqual(store.rows.map(\.port), [3000, 5173, 5174, 8080])
    XCTAssertEqual(Filter.timed.matching(store.rows, query: "").count, 3)
    XCTAssertEqual(Filter.none.matching(store.rows, query: "").count, 1)
    XCTAssertEqual(store.snapshot?.count, 6)
    store.display.showProtected = true
    XCTAssertEqual(store.portCount, 6)
    XCTAssertEqual(Filter.protected.matching(store.rows, query: "").count, 2)
    store.display.showProtected = false
    store.display.grouped = true
    store.snapshot = try multiPortSnapshot()
    let items = store.display.items(store.rows, expanded: [])
    XCTAssertEqual(store.portCount, 6)
    XCTAssertEqual(items.count, 4)
    XCTAssertTrue(items.allSatisfy { $0.protected == 0 })
    snapshot.targets.removeAll { $0.protectedReason == nil }
    store.snapshot = snapshot
    XCTAssertTrue(store.rows.isEmpty)
    XCTAssertEqual(store.portCount, 0)
    XCTAssertEqual(store.protectedPortCount, 2)
    store.display.showProtected = true
    XCTAssertEqual(store.rows.map(\.port), [5432, 7000])
  }

  @MainActor func testFullNameHeight() throws {
    _ = NSApplication.shared
    let target = try XCTUnwrap(multiPortSnapshot().targets.last)
    func height(_ full: Bool) -> CGFloat {
      let view = ProcessName(target: target, full: full).frame(width: 103).lineLimit(1)
      return NSHostingView(rootView: view).fittingSize.height
    }
    XCTAssertGreaterThan(height(true), height(false))
  }

  func testFixture() throws {
    let s = try Snapshot.example()
    XCTAssertEqual(s.count, 6)
    XCTAssertEqual(s.timed, 3)
    XCTAssertEqual(s.rows[1].target.scope, ":5173")
    XCTAssertEqual(s.rows[1].target.schedule.caption(s.capturedAt), "18m left")
    XCTAssertTrue(s.rows[1].matches("hollow"))
    XCTAssertEqual(s.targets.reduce(0) { $0 + ($1.rssBytes ?? 0) }, 1460 << 20)
    XCTAssertFalse(Filter.none.allows(s.targets[3]))
  }
  func testCountdownWarning() throws {
    let now = Date()
    for mode in [Mode.lease, .curfew] {
      let schedule = Schedule(mode: mode, deadline: now.addingTimeInterval(120))
      XCTAssertFalse(schedule.isDueSoon(now.addingTimeInterval(-1)))
      XCTAssertTrue(schedule.isDueSoon(now))
      XCTAssertEqual(schedule.caption(now), "2:00 left")
      XCTAssertTrue(schedule.isDueSoon(now.addingTimeInterval(120)))
      XCTAssertEqual(schedule.caption(now.addingTimeInterval(120)), "Due")
    }
    XCTAssertFalse(Schedule(mode: .none).isDueSoon(now))
  }

  @MainActor func testBadgeContrast() {
    for scheme in [ColorScheme.light, .dark] {
      var environment = EnvironmentValues()
      environment.colorScheme = scheme
      func luminance(_ color: Color) -> Float {
        let rgb = color.resolve(in: environment)
        return 0.2126 * rgb.linearRed + 0.7152 * rgb.linearGreen + 0.0722 * rgb.linearBlue
      }
      for style in [PortStyle.unlimited, .lease, .curfew, .protected, .danger] {
        let ink = luminance(style.ink)
        let fill = luminance(style.fill)
        let ratio = (max(ink, fill) + 0.05) / (min(ink, fill) + 0.05)
        XCTAssertGreaterThanOrEqual(ratio, 4.5, "\(scheme) \(style)")
        if scheme == .light { XCTAssertLessThan(ink, fill) }
        else { XCTAssertGreaterThan(ink, fill) }
      }
    }
  }

  func testTime() throws {
    let z = TimeZone(identifier: "America/New_York")!
    let d = try Date("2026-11-01T05:31:00Z", strategy: .iso8601)
    XCTAssertEqual(
      curfew(now: d, hour: 1, minute: 30, zone: z)?.ISO8601Format(), "2026-11-01T06:30:00Z")
    XCTAssertNil(
      curfew(
        now: try Date("2026-03-08T06:00:00Z", strategy: .iso8601), hour: 2, minute: 30, zone: z))
  }
  func testService() throws {
    guard ProcessInfo.processInfo.environment["PORTSIDE_TEST_SOCKET"] == "1" else {
      throw XCTSkip("Opt in with a temporary service")
    }
    let c = Socket()
    let q = Request(op: "subscribe", visible: true)
    try c.open(q)
    let snap = try c.read(Snapshot.self, id: q.id)
    XCTAssertEqual(snap.source, "live")
    let next = try c.read(Snapshot.self, id: nil)
    XCTAssertGreaterThan(next.sequence, snap.sequence)
    if let id = ProcessInfo.processInfo.environment["PORTSIDE_TEST_CHILD"] {
      let target = try XCTUnwrap(next.targets.first(where: { $0.id == id }))
      let request = Request(
        op: "lease", target: id, ifRevision: target.revision, durationSeconds: 2700)
      let action = Socket()
      try action.open(request)
      _ = try action.read(Receipt.self, id: request.id)
      let event = try c.read(Snapshot.self, id: nil)
      XCTAssertEqual(event.targets.first(where: { $0.id == id })?.schedule.mode, .lease)
    }
  }
  @MainActor func testMenuBarMark() throws {
    _ = NSApplication.shared
    let images = [PortsideMark.anchor, PortsideMark.dueSoon, PortsideMark.unavailable]
    for image in images {
      XCTAssertTrue(image.isTemplate)
      XCTAssertEqual(image.size, NSSize(width: 18, height: 18))
    }
    let drawings = try images.map { try XCTUnwrap($0.tiffRepresentation) }
    XCTAssertEqual(Set(drawings).count, 3)
  }

  @MainActor func testPanelSizing() throws {
    _ = NSApplication.shared
    let snapshot = try Snapshot.example()
    let store = Store(preview: snapshot)
    store.display.showProtected = true
    store.display.column = .rss
    func size<V: View>(_ view: V) -> CGSize {
      NSHostingView(rootView: view.environmentObject(store)).fittingSize
    }
    let filters = size(ListenerFilters(filter: .constant(.all)))
    let sort = size(SortControls())
    let options = size(ViewOptions())
    let shield = size(ProtectedVisibility(filter: .constant(.all)))
    let action = size(Button("Set curfew") {}.buttonStyle(PanelButtonStyle(primary: true)))
    for control in [filters, sort, options, shield, action] {
      XCTAssertEqual(control.height, Panel.target, accuracy: 1)
    }
    XCTAssertGreaterThanOrEqual(Panel.target, 26)
    let addedHeight = size(MenuPanel(showingView: true)).height - size(MenuPanel()).height
    XCTAssertEqual(addedHeight, Panel.target, accuracy: 1)
    XCTAssertLessThanOrEqual(filters.width + shield.width + 6, 394 - 24)
    for target in snapshot.targets {
      let badge = size(Status(t: target))
      XCTAssertLessThan(badge.height, Panel.controlHeight)
      XCTAssertLessThanOrEqual(badge.width, try XCTUnwrap(Column.stop.size))
      XCTAssertEqual(badge.width, Panel.badgeWidth)
    }
    let grouped = DisplayOptions(grouped: true).items(try multiPortSnapshot().rows, expanded: [])
    let group = try XCTUnwrap(grouped.first { $0.listener == nil })
    XCTAssertEqual(size(Status(group: group)), size(Status(t: group.members[0].target)))
  }

  @MainActor func testRender() throws {
    let s = try Snapshot.example()
    let stack = try multiPortSnapshot()
    _ = NSApplication.shared
    for dark in [false, true] {
      let store = Store(preview: s)
      func render<V: View>(_ view: V, _ name: String, _ width: CGFloat, _ height: CGFloat? = nil) throws {
        let host = NSHostingView(
          rootView: view.environmentObject(store).environment(\.colorScheme, dark ? .dark : .light)
            .frame(width: width, height: height).background(Color(nsColor: .windowBackgroundColor)))
        host.frame = CGRect(x: 0, y: 0, width: width, height: height ?? host.fittingSize.height)
        host.appearance = NSAppearance(named: dark ? .darkAqua : .aqua)
        let win = NSWindow(
          contentRect: host.bounds, styleMask: .borderless, backing: .buffered, defer: false)
        win.contentView = host
        win.appearance = host.appearance
        win.displayIfNeeded()
        host.layoutSubtreeIfNeeded()
        // The scroll view measures its children during the first layout pass.
        if height == nil {
          win.setContentSize(host.fittingSize)
          host.layoutSubtreeIfNeeded()
          XCTAssertEqual(host.bounds.width, width, accuracy: 1, name)
          if name == "menu-default" {
            XCTAssertLessThanOrEqual(host.bounds.height, 335)
          }
        }
        let rep = try XCTUnwrap(host.bitmapImageRepForCachingDisplay(in: host.bounds))
        host.cacheDisplay(in: host.bounds, to: rep)
        if let folder = ProcessInfo.processInfo.environment["PORTSIDE_CAPTURE"] {
          try rep.representation(using: .png, properties: [:])!.write(
            to: URL(fileURLWithPath: folder + "/\(name)-\(dark ? "dark":"light").png"))
        }
      }
      try render(HStack(spacing: 24) {
        MenuBarLabel(image: PortsideMark.anchor, count: 1, warning: "")
        MenuBarLabel(image: PortsideMark.anchor, count: 11, warning: "")
        MenuBarLabel(image: PortsideMark.dueSoon, count: 11, warning: "Stop due soon")
        MenuBarLabel(image: PortsideMark.unavailable, count: nil, warning: "Offline")
      }, "menu-bar", 272, 30)
      try render(MenuPanel(expanded: s.rows[1].id), "menu", 394)
      try render(Desktop(selected: s.rows[1].id), "desktop", 940, 530)
      try render(Desktop(selected: s.rows.last?.id), "desktop-small", 810, 420)
      try render(MenuPanel(expanded: s.rows[2].id), "menu-curfew", 394)
      try render(MenuPanel(), "menu-default", 394)
      try render(MenuPanel(showingView: true), "menu-options", 394)
      try render(ScheduleEditor(s.rows[1].target, now: store.now, editing: true).padding(), "lease-editor", 320)
      try render(ScheduleEditor(s.rows[2].target, now: store.now, editing: true).padding(), "curfew-editor", 320)
      try render(Desktop(selected: s.rows[1].id, showingView: true), "desktop-options", 940, 530)
      store.display.showProtected = true
      try render(MenuPanel(), "menu-revealed", 394)
      try render(Desktop(selected: s.rows[3].id), "desktop-protected", 940, 530)
      try render(Desktop(selected: s.rows[4].id), "desktop-network", 940, 530)
      store.connected = false
      try render(MenuPanel(), "menu-offline", 394)
      store.connected = true
      try render(Desktop(selected: s.rows[1].id), "narrow-revealed", 490, 610)
      let deadline = try XCTUnwrap(s.rows[1].target.schedule.deadline)
      store.snapshot = Snapshot(
        schema: s.schema, source: s.source, sequence: s.sequence,
        capturedAt: deadline.addingTimeInterval(-89), partial: false, targets: s.targets,
        notice: nil)
      try render(MenuPanel(), "menu-warning", 394)
      store.snapshot = stack
      store.display = DisplayOptions(grouped: true, fullProcess: true, showProtected: true)
      let key = s.rows[1].groupID
      try render(MenuPanel(openGroups: [key]), "menu-full", 394)
      try render(Desktop(selected: key, openGroups: [key]), "desktop-full", 1000, 650)
      try render(Desktop(selected: key, openGroups: [key]), "narrow-full", 490, 610)
      store.display.column = .rss
      store.display.ascending = false
      try render(MenuPanel(openGroups: [key]), "menu-group-memory", 394)
      try render(MenuPanel(filter: .none, query: "worker"), "menu-search", 394)
      try render(Desktop(selected: key), "desktop-sort", 810, 420)
      try render(MenuPanel(filter: .protected, query: "worker"), "menu-empty", 394)
      store.display.showProtected = false
      try render(MenuPanel(), "menu-filtered", 394)
      try render(Desktop(selected: key), "desktop-filtered", 490, 440)
      var onlyProtected = s
      onlyProtected.targets.removeAll { $0.protectedReason == nil }
      store.snapshot = onlyProtected
      try render(MenuPanel(), "menu-only-protected", 394)
    }
  }
}
