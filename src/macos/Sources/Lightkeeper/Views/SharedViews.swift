import SwiftUI

struct Status: View {
  @EnvironmentObject var store: Store
  @Environment(\.colorSchemeContrast) private var contrast
  let t: Target
  private var schedule: Schedule { t.schedule }
  private var protected: Bool { t.protectedReason != nil }

  var body: some View {
    if schedule.deadline != nil && !protected {
      TimelineView(.periodic(from: .now, by: 1)) { _ in badge }
    } else {
      badge
    }
  }

  private var badge: some View {
    let now = store.now
    let urgent = schedule.isDueSoon(now)
    let stopping = store.isStopping(t.id)
    let style: PortStyle = stopping ? .curfew : protected ? .protected : urgent ? .danger : schedule.mode.style
    let label = stopping ? "Stopping…" : protected ? "Protected" : schedule.caption(now)
    let description = stopping || protected || schedule.mode == .none ? label : schedule.mode.label + ", " + label
    let shape = RoundedRectangle(cornerRadius: 5)
    return HStack(spacing: 4) {
      Image(systemName: stopping ? "hourglass" : protected ? "shield.fill" : schedule.mode.symbol)
        .font(.system(size: 10, weight: .medium))
      ViewThatFits(in: .horizontal) {
        Text(label)
        Text(label.replacingOccurrences(of: " left", with: ""))
      }
    }
    .font(Panel.control).monospacedDigit().lineLimit(1)
    .padding(.horizontal, 6).frame(width: Panel.badgeWidth).frame(minHeight: 18)
    .foregroundStyle(style.ink)
    .background(style.fill, in: shape)
    .overlay {
      if contrast == .increased { shape.strokeBorder(style.ink) }
    }
    .accessibilityElement(children: .ignore)
    .accessibilityLabel(description)
    .help(description)
  }
}

// The leading edge moves first, then the trailing edge catches up. Neither
// edge represents elapsed time or a fraction of the work completed.
struct StopSweep: Shape {
  var phase: Double
  var animatableData: Double {
    get { phase }
    set { phase = newValue }
  }

  func path(in rect: CGRect) -> Path {
    let position = phase - floor(phase)
    func edge(_ start: Double) -> CGFloat {
      let t = min(1, max(0, (position - start) / 0.66))
      return rect.minX + rect.width * t * t * (3 - 2 * t)
    }
    let left = edge(0.34)
    return Capsule().path(in: CGRect(x: left, y: rect.minY, width: edge(0) - left, height: rect.height))
  }
}

private struct StopFeedback: View {
  let stops: [StopProgress]
  @Environment(\.accessibilityReduceMotion) private var reduceMotion

  var body: some View {
    if !stops.isEmpty {
      let scope = stops.map { "\($0.owner) \($0.scope)" }.joined(separator: ", ")
      let title = stops.count == 1 ? "Stopping \(scope)" : "Stopping \(stops.count) processes"
      VStack(alignment: .leading, spacing: 4) {
        Text(title).font(Panel.control).lineLimit(1).truncationMode(.middle)
        Capsule().fill(Color.brand.opacity(0.14))
          .overlay {
            if reduceMotion {
              KeyframeAnimator(initialValue: 0.25) { opacity in
                Capsule().fill(Color.brand.opacity(opacity))
              } keyframes: { _ in
                CubicKeyframe(0.65, duration: 0.85)
                CubicKeyframe(0.25, duration: 0.85)
              }
            } else {
              KeyframeAnimator(initialValue: 0.16) { phase in
                StopSweep(phase: phase).fill(Color.brand)
              } keyframes: { _ in
                LinearKeyframe(1.16, duration: 1.3)
              }
            }
          }
          .frame(height: 4).accessibilityHidden(true)
      }
      .foregroundStyle(Color.brand).padding(.top, 4).help(scope)
    }
  }
}

struct Health<Actions: View>: View {
  @EnvironmentObject var store: Store
  @ViewBuilder var actions: Actions

  var body: some View {
    let partial = store.snapshot?.partial == true
    let healthy = store.connected && !partial
    let offline = store.snapshot == nil ? "Offline" : "Offline · stale data"
    let label = !store.connected ? offline : partial ? "Partial scan"
      : store.snapshot?.source == "demo" ? "Demo" : "Local Mac"
    let notice = store.message.isEmpty ? store.snapshot?.notice ?? "" : store.message
    VStack(alignment: .leading, spacing: 2) {
      if healthy { StopFeedback(stops: store.activeStops) }
      if !notice.isEmpty {
        Text(notice).font(Panel.detail).fixedSize(horizontal: false, vertical: true).padding(.top, 3)
      }
      HStack(spacing: 6) {
        if healthy {
          Circle().fill(PortStyle.unlimited.ink).frame(width: 7, height: 7)
        } else {
          Image(systemName: "exclamationmark.triangle.fill").foregroundStyle(PortStyle.danger.ink)
        }
        Text(label).fontWeight(.medium)
          .foregroundStyle(healthy ? Color.detail : PortStyle.danger.ink)
        if !store.connected {
          Button { store.connect() } label: {
            Text("Reconnect").font(Panel.control).frame(height: Panel.target).contentShape(Rectangle())
          }.buttonStyle(.plain).foregroundStyle(Color.brand).fixedSize()
        } else if let s = store.snapshot {
          Text("·")
          Text("\(s.timed) scheduled").monospacedDigit()
            .accessibilityLabel("\(s.timed) scheduled stops")
        }
        Spacer(minLength: 4)
        actions
      }.foregroundStyle(Color.detail).lineLimit(1).frame(minHeight: Panel.target)
    }.font(Panel.caption).padding(.horizontal, 12).padding(.vertical, 2)
  }
}

extension Health where Actions == EmptyView {
  init() { self.init { EmptyView() } }
}

struct Empty: View {
  @EnvironmentObject var store: Store
  var body: some View {
    VStack(spacing: 8) {
      Image(systemName: "network").font(.title).foregroundStyle(Color.brand)
      if !store.display.showProtected && store.snapshot?.targets.isEmpty == false {
        Text("All listening ports are protected").font(Panel.heading)
      } else {
        Text(store.connected ? "No listening ports found" : "Service unavailable").font(Panel.heading)
      }
      if let s = store.snapshot {
        Text("Last scan " + s.capturedAt.formatted(date: .omitted, time: .standard))
      }
      if !store.connected { Text("Start lightkeeper daemon to connect.") }
    }.font(Panel.detail).foregroundStyle(Color.detail).frame(maxWidth: .infinity).padding(.horizontal, 16).padding(.vertical, 14)
  }
}
