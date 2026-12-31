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
    options.sort(by: .rss)
    XCTAssertEqual(options.items(s.rows, expanded: []).first?.id, group.id)
    options.sort(by: .stop)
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

  @MainActor func testHideProtected() throws {
    var snapshot = try Snapshot.example()
    let store = Store(preview: snapshot)
    XCTAssertEqual(store.portCount, 6)
    store.display.hideProtected = true
    XCTAssertEqual(store.portCount, 4)
    XCTAssertEqual(store.rows.map(\.port), [3000, 5173, 5174, 8080])
    XCTAssertEqual(store.snapshot?.count, 6)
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
    store.display.hideProtected = false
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
  @MainActor func testRender() throws {
    let s = try Snapshot.example()
    let stack = try multiPortSnapshot()
    _ = NSApplication.shared
    for dark in [false, true] {
      let store = Store(preview: s)
      func render<V: View>(_ view: V, _ name: String, _ width: CGFloat, _ height: CGFloat) throws {
        let host = NSHostingView(
          rootView: view.environmentObject(store).environment(\.colorScheme, dark ? .dark : .light)
            .frame(width: width, height: height).background(Color(nsColor: .windowBackgroundColor)))
        host.frame = CGRect(x: 0, y: 0, width: width, height: height)
        host.appearance = NSAppearance(named: dark ? .darkAqua : .aqua)
        let win = NSWindow(
          contentRect: host.bounds, styleMask: .borderless, backing: .buffered, defer: false)
        win.contentView = host
        win.appearance = host.appearance
        win.displayIfNeeded()
        host.layoutSubtreeIfNeeded()
        let rep = try XCTUnwrap(host.bitmapImageRepForCachingDisplay(in: host.bounds))
        host.cacheDisplay(in: host.bounds, to: rep)
        if let folder = ProcessInfo.processInfo.environment["PORTSIDE_CAPTURE"] {
          try rep.representation(using: .png, properties: [:])!.write(
            to: URL(fileURLWithPath: folder + "/\(name)-\(dark ? "dark":"light").png"))
        }
      }
      try render(MenuPanel(expanded: s.rows[1].id), "menu", 394, 650)
      try render(Desktop(selected: s.rows[1].id), "desktop", 1000, 610)
      store.snapshot = stack
      store.display = DisplayOptions(grouped: true, fullProcess: true)
      let key = s.rows[1].groupID
      try render(MenuPanel(openGroups: [key]), "menu-full", 394, 638)
      try render(Desktop(selected: key, openGroups: [key]), "desktop-full", 1000, 650)
      try render(Desktop(selected: key, openGroups: [key]), "narrow-full", 490, 610)
      store.display.hideProtected = true
      try render(MenuPanel(), "menu-filtered", 394, 380)
      try render(Desktop(selected: key), "desktop-filtered", 490, 440)
    }
  }
}
