import SwiftUI

extension Color {
  static let brand = Color(
    nsColor: NSColor(name: nil) { a in
      a.bestMatch(from: [.darkAqua, .aqua]) == .darkAqua
        ? NSColor(srgbRed: 0.76, green: 0.69, blue: 1, alpha: 1)
        : NSColor(srgbRed: 0.35, green: 0.24, blue: 0.76, alpha: 1)
    })
  static let action = Color(red: 0.39, green: 0.28, blue: 0.82)
}
struct Status: View {
  let t: Target
  let now: Date
  var body: some View {
    let protected = t.protectedReason != nil
    let mode = t.schedule.mode
    let label = protected ? "Protected" : t.schedule.caption(now)
    HStack(spacing: 4) {
      Image(systemName: protected ? "shield" : mode.symbol).font(.system(size: 11, weight: .medium))
      Text(label).monospacedDigit()
    }.font(.callout).lineLimit(1)
      .foregroundStyle(
        protected || mode == .none ? Color.secondary : mode == .lease ? Color.blue : Color.brand
      )
      .accessibilityElement(children: .combine)
  }
}

struct Health: View {
  @EnvironmentObject var store: Store
  var body: some View {
    let label =
      !store.connected
      ? "Offline · stale"
      : store.snapshot?.partial == true
        ? "Some processes are hidden" : store.snapshot?.source == "demo" ? "Demo" : "Local Mac"
    VStack(alignment: .leading, spacing: 4) {
      if !store.message.isEmpty || store.snapshot?.notice != nil {
        Text(store.message.isEmpty ? store.snapshot?.notice ?? "" : store.message).font(.callout)
          .fixedSize(horizontal: false, vertical: true)
      }
      HStack(spacing: 6) {
        Circle().fill(store.usable ? .green : .orange).frame(width: 7, height: 7)
        Text(label)
        if !store.connected { Button("Reconnect") { store.connect() }.buttonStyle(.link) }
        Spacer()
        if let s = store.snapshot {
          Text("\(s.timed) scheduled stop\(s.timed==1 ? "":"s")")
        }
      }.foregroundStyle(.secondary)
    }.font(.callout).padding(.horizontal, 15).padding(.vertical, 10)
  }
}
struct Empty: View {
  @EnvironmentObject var store: Store
  var body: some View {
    VStack(spacing: 8) {
      Image(systemName: "network").font(.title).foregroundStyle(Color.brand)
      if store.display.hideProtected && store.snapshot?.targets.isEmpty == false {
        Text("All listening ports are protected").font(.headline)
        Button("Show Protected Ports") { store.display.hideProtected = false }
      } else {
        Text(store.connected ? "No listening ports found" : "Service unavailable").font(.headline)
      }
      if let s = store.snapshot {
        Text("Last scan " + s.capturedAt.formatted(date: .omitted, time: .standard))
      }
      if !store.connected { Text("Start portside daemon to connect.") }
    }.foregroundStyle(.secondary).frame(maxWidth: .infinity).padding(24)
  }
}
