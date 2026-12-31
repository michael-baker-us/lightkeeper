import SwiftUI

struct Status: View {
  @EnvironmentObject var store: Store
  @Environment(\.colorSchemeContrast) private var contrast
  private let schedule: Schedule
  private let protected: Bool
  private let group: Bool

  init(t: Target) {
    schedule = t.schedule
    protected = t.protectedReason != nil
    group = false
  }

  init(group item: ListenerItem) {
    schedule = item.next ?? Schedule(mode: .none)
    protected = item.protected == item.processes
    group = true
  }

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
    let style: PortStyle = protected ? .protected : urgent ? .danger : schedule.mode.style
    let caption = protected ? "Protected" : schedule.caption(now)
    let next = group && !protected && schedule.deadline != nil
    let short = caption.replacingOccurrences(of: " left", with: "")
    let label = next ? "Next " + short : caption
    let description = protected || schedule.mode == .none ? label : schedule.mode.label + ", " + label
    let shape = RoundedRectangle(cornerRadius: 5)
    return HStack(spacing: 4) {
      Image(systemName: protected ? "shield.fill" : schedule.mode.symbol)
        .font(.system(size: 10, weight: .medium))
      ViewThatFits(in: .horizontal) {
        Text(label)
        Text(short)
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
