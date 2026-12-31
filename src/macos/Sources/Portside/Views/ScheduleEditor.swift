import SwiftUI

struct ScheduleEditor: View {
  @EnvironmentObject var store: Store
  let t: Target
  var cancel: (() -> Void)?
  @State private var mode: Mode
  @State private var input: String
  @State private var clock: Date
  @State private var asking = false
  @State private var preview: Date?
  @State private var review = false
  @State private var revision: Int64
  @State private var dirty = false
  @State private var sent = false
  init(_ target: Target, now: Date, cancel: (() -> Void)? = nil) {
    t = target
    self.cancel = cancel
    _mode = State(initialValue: target.schedule.mode)
    _input = State(initialValue: Self.minutes(target, now))
    _clock = State(
      initialValue: target.schedule.mode == .curfew
        ? target.schedule.deadline ?? now : now.addingTimeInterval(3600))
    _revision = State(initialValue: target.revision)
  }
  static func minutes(_ t: Target, _ now: Date) -> String {
    if t.schedule.mode == .lease, let date = t.schedule.deadline {
      return String(max(1, Int(ceil(date.timeIntervalSince(now) / 60))))
    }
    return "60"
  }
  var seconds: Int? {
    guard input.allSatisfy({ $0.isASCII && $0.isNumber }), let value = Int(input),
      (1...525600).contains(value)
    else { return nil }
    return value * 60
  }
  func reset() {
    mode = t.schedule.mode
    input = Self.minutes(t, store.now)
    clock =
      t.schedule.mode == .curfew
      ? t.schedule.deadline ?? store.now : store.now.addingTimeInterval(3600)
    asking = false
    dirty = false
    revision = t.revision
    resolve()
  }
  func resolve() {
    let cal = Calendar.current
    preview = curfew(
      now: store.now, hour: cal.component(.hour, from: clock),
      minute: cal.component(.minute, from: clock), zone: .current)
  }
  func submit(_ stop: Bool = false) {
    guard revision == t.revision else {
      review = true
      return
    }
    var q = Request(
      op: stop ? "stop" : mode == .none ? "release" : mode == .lease ? "lease" : "at", target: t.id,
      ifRevision: revision)
    if !stop && mode == .lease {
      guard let seconds else { return }
      q.durationSeconds = seconds
    }
    if !stop && mode == .curfew {
      guard let preview, preview > store.now else {
        resolve()
        review = true
        return
      }
      q.deadline = preview.ISO8601Format()
      q.zone = TimeZone.current.identifier
    }
    sent = true
    dirty = false
    store.apply(q)
  }
  func day(_ d: Date) -> String {
    let now = store.now
    let cal = Calendar.current
    let name =
      cal.isDate(d, inSameDayAs: now)
      ? "Today"
      : cal.isDate(d, inSameDayAs: cal.date(byAdding: .day, value: 1, to: now) ?? now)
        ? "Tomorrow" : d.formatted(date: .abbreviated, time: .omitted)
    let offset = TimeZone.current.secondsFromGMT(for: d)
    let zone = String(
      format: "UTC%@%02d:%02d", offset < 0 ? "−" : "+", abs(offset) / 3600, abs(offset) / 60 % 60)
    return name + " " + d.formatted(date: .omitted, time: .shortened) + " · " + zone
  }
  var body: some View {
    VStack(alignment: .leading, spacing: 10) {
      if let reason = t.reason {
        Label(reason + " · Read only", systemImage: "lock").foregroundStyle(.secondary)
      } else {
        if review {
          Label(
            "Schedule changed. Review before applying.", systemImage: "arrow.triangle.2.circlepath"
          ).foregroundStyle(.orange)
        }
        HStack(spacing: 2) {
          ForEach(Mode.allCases, id: \.self) { opt in
            Button {
              mode = opt
            } label: {
              HStack(spacing: 4) {
                Image(systemName: opt.symbol).font(.caption)
                Text(opt.label)
              }
              .frame(maxWidth: .infinity).frame(height: 26)
              .background(
                mode == opt ? Color(nsColor: .controlBackgroundColor) : Color.clear,
                in: RoundedRectangle(cornerRadius: 6)
              )
              .contentShape(Rectangle())
            }.buttonStyle(.plain).accessibilityAddTraits(mode == opt ? .isSelected : [])
          }
        }.padding(3).background(Color.primary.opacity(0.07), in: RoundedRectangle(cornerRadius: 9))
        switch mode {
        case .none:
          Text("Leave the process running without a deadline.").foregroundStyle(.secondary)
            .fixedSize(horizontal: false, vertical: true)
        case .lease:
          HStack(spacing: 6) {
            Text("Stop in")
            TextField("Min", text: $input).textFieldStyle(.roundedBorder).frame(width: 58)
              .accessibilityLabel("Lease in minutes")
            Text("min")
            Spacer(minLength: 0)
            ForEach([30, 60, 120], id: \.self) { n in
              Button(n == 30 ? "30m" : "\(n/60)h") { input = String(n) }
                .buttonStyle(.bordered).tint(input == String(n) ? .brand : nil)
            }
          }
          if let seconds {
            Text(day(store.now.addingTimeInterval(Double(seconds)))).monospacedDigit()
              .foregroundStyle(.secondary)
          } else {
            Text("Enter 1 to 525600 whole minutes.").foregroundStyle(.red)
          }
        case .curfew:
          DatePicker("Stop at", selection: $clock, displayedComponents: .hourAndMinute)
            .datePickerStyle(.field)
          if let preview {
            Text(day(preview)).foregroundStyle(.secondary)
          } else {
            Text("This local time does not exist.").foregroundStyle(.red)
          }
        }
        Text("PID " + String(t.pid) + "  ·  " + t.scope).font(
          .system(.caption, design: .monospaced)
        )
        .foregroundStyle(.secondary).fixedSize(horizontal: false, vertical: true)
        HStack(spacing: 8) {
          Button("Stop now…", role: .destructive) { asking = true }.buttonStyle(.plain)
            .foregroundStyle(.red)
          Spacer(minLength: 0)
          Button("Cancel") {
            review = false
            reset()
            cancel?()
          }.buttonStyle(.plain)
          Button(mode == .none ? "Apply" : mode == .lease ? "Set lease" : "Set curfew") { submit() }
            .buttonStyle(ApplyStyle())
            .disabled(mode == .lease && seconds == nil || mode == .curfew && preview == nil)
        }
        .alert("Stop \(t.owner) now?", isPresented: $asking) {
          Button("Cancel", role: .cancel) {}
          Button("Stop process", role: .destructive) { submit(true) }
        } message: {
          Text("Send SIGTERM to PID " + String(t.pid) + " on " + t.scope + ".")
        }
      }
    }.font(.callout).controlSize(.small)
      .disabled(!store.usable || revision != t.revision)
      .onAppear { resolve() }
      .onChange(of: mode) {
        dirty = true
        resolve()
      }
      .onChange(of: clock) {
        dirty = true
        resolve()
      }
      .onChange(of: input) { dirty = true }
      .onChange(of: t.revision) {
        review = !sent && (dirty || asking)
        reset()
        sent = false
      }
      .onChange(of: store.connected) { if !store.connected { asking = false } }
  }
}

private struct ApplyStyle: ButtonStyle {
  @Environment(\.isEnabled) var enabled
  func makeBody(configuration: Configuration) -> some View {
    configuration.label.fontWeight(.medium).foregroundStyle(.white).padding(.horizontal, 12).frame(
      height: 28
    )
    .background(Color.action, in: RoundedRectangle(cornerRadius: 8))
    .opacity(enabled ? (configuration.isPressed ? 0.8 : 1) : 0.45)
  }
}
