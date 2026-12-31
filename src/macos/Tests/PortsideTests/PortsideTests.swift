import SwiftUI
import XCTest

@testable import Portside

final class PortsideTests: XCTestCase {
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
    let store = Store(preview: s)
    _ = NSApplication.shared
    for dark in [false, true] {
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
    }
  }
}
