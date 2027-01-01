import SwiftUI

struct ScheduleEditor: View {
  @EnvironmentObject var store: Store
  let t: Target
  let inlineStop: Bool
  @State private var editing: Bool
  @State private var mode: Mode
  @State private var input: String
  @State private var clock: Date
  @State private var asking = false
  @State private var preview: Date?
  @State private var review = false
  @State private var revision: Int64
  @State private var sent = false
  init(_ target: Target, now: Date, editing: Bool = false, inlineStop: Bool = false) {
    t = target
    self.inlineStop = inlineStop
    _editing = State(initialValue: editing)
    _mode = State(initialValue: target.schedule.mode == .none ? .lease : target.schedule.mode)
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
    mode = t.schedule.mode == .none ? .lease : t.schedule.mode
    input = Self.minutes(t, store.now)
    clock =
      t.schedule.mode == .curfew
      ? t.schedule.deadline ?? store.now : store.now.addingTimeInterval(3600)
    asking = false
    revision = t.revision
    resolve()
  }
  func resolve() {
    guard mode == .curfew else { return }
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
    VStack(alignment: .leading, spacing: 6) {
      Text("PID " + String(t.pid) + "  ·  " + t.scope)
        .font(Panel.caption.monospaced()).foregroundStyle(Color.detail)
        .fixedSize(horizontal: false, vertical: true)
      if let reason = t.reason {
        Label(reason + " · Read only", systemImage: "lock.fill")
          .foregroundStyle(PortStyle.protected.ink)
      } else {
        if review {
          Label("Schedule changed. Review before applying.", systemImage: "arrow.triangle.2.circlepath")
            .foregroundStyle(PortStyle.protected.ink)
        }
        if let date = t.schedule.deadline {
          Text((editing ? "Current stop " : "Stops ") + date.formatted(date: .abbreviated, time: .standard))
            .foregroundStyle(Color.detail)
        }
        if editing { draft }
        HStack(spacing: 8) {
          if editing {
            Spacer()
            Button("Cancel") {
              review = false
              editing = false
              reset()
            }.buttonStyle(PanelButtonStyle())
            Button(mode == .none ? "Remove stop" : mode == .lease ? "Set lease" : "Set curfew") {
              submit()
            }.buttonStyle(PanelButtonStyle(primary: true))
              .disabled(mode == .lease && seconds == nil || mode == .curfew && preview == nil
                        || mode == .none && t.schedule.mode == .none)
          } else if inlineStop && asking {
            // Keep Cancel under the original click so a double click cannot confirm.
            Text("Stop \(t.owner)?").font(Panel.heading).lineLimit(1).truncationMode(.middle)
            Spacer(minLength: 0)
            Button(role: .destructive) {
              asking = false
              submit(true)
            } label: {
              Text("Stop process").foregroundStyle(PortStyle.danger.ink)
                .panelControl(fill: PortStyle.danger.fill)
            }.buttonStyle(.plain).fixedSize()
              .accessibilityHint("Send SIGTERM to PID \(t.pid) on \(t.scope)")
            Button(role: .cancel) { asking = false } label: {
              Text("Cancel").panelControl(width: 64)
            }.buttonStyle(.plain).fixedSize()
          } else {
            Button(t.schedule.mode == .none ? "Set schedule…" : "Edit schedule…") {
              reset()
              review = false
              editing = true
            }.buttonStyle(PanelButtonStyle(primary: true))
            Spacer()
            if inlineStop {
              stopButton
            } else {
              stopButton.alert("Stop \(t.owner) now?", isPresented: $asking) {
                Button("Cancel", role: .cancel) {}
                Button("Stop process", role: .destructive) { submit(true) }
              } message: {
                Text("Send SIGTERM to PID " + String(t.pid) + " on " + t.scope + ".")
              }
            }
          }
        }
      }
    }.font(Panel.detail).controlSize(.small)
      .disabled(!store.usable || store.isStopping(t.id) || revision != t.revision)
      .onChange(of: store.isStopping(t.id)) {
        if store.isStopping(t.id) { asking = false }
      }
      .onAppear { if editing { resolve() } }
      .onChange(of: mode) { resolve() }
      .onChange(of: clock) { resolve() }
      .onChange(of: t.revision) {
        review = !sent && (editing || asking)
        if sent { editing = false }
        reset()
        sent = false
      }
      .onChange(of: store.usable) { if !store.usable { asking = false } }
      .onDisappear { asking = false }
  }

  private var stopButton: some View {
    Button(role: .destructive) { asking = true } label: {
      Text("Stop now…").font(Panel.control).frame(height: Panel.target)
        .contentShape(Rectangle())
    }.buttonStyle(.plain).foregroundStyle(PortStyle.danger.ink)
  }

  @ViewBuilder private var draft: some View {
    HStack(spacing: 1) {
      ForEach(Mode.allCases.filter { $0 != .none || t.schedule.mode != .none }, id: \.self) { opt in
        Button {
          mode = opt
        } label: {
          HStack(spacing: 4) {
            Image(systemName: opt.symbol).foregroundStyle(opt.style.ink)
            Text(opt.label)
          }
          .frame(maxWidth: .infinity)
          .segment(selected: mode == opt, tint: opt.style.ink)
        }.buttonStyle(.plain)
          .accessibilityAddTraits(mode == opt ? .isSelected : [])
      }
    }.segmentTrack()
    switch mode {
    case .none:
      Text("Remove the scheduled stop and keep running.").foregroundStyle(Color.detail)
        .fixedSize(horizontal: false, vertical: true)
    case .lease:
      HStack(spacing: 6) {
        Text("Stop in")
        TextField("Min", text: $input).textFieldStyle(.roundedBorder).frame(width: 58)
          .accessibilityLabel("Lease in minutes")
        Text("min")
        Spacer(minLength: 0)
        ForEach([30, 60, 120], id: \.self) { n in
          let selected = input == String(n)
          Button { input = String(n) } label: {
            Text(n == 30 ? "30m" : "\(n/60)h")
              .foregroundStyle(selected ? Color.brand : Color.primary)
              .panelControl(width: 36, fill: selected ? Color.brand.opacity(0.12) : Panel.surface)
          }.buttonStyle(.plain)
          .accessibilityAddTraits(selected ? .isSelected : [])
        }
      }
      if let seconds {
        Text("New stop " + day(store.now.addingTimeInterval(Double(seconds)))).monospacedDigit()
          .foregroundStyle(Color.detail)
      } else {
        Text("Enter 1 to 525600 whole minutes.").foregroundStyle(PortStyle.danger.ink)
      }
    case .curfew:
      DatePicker("Stop at", selection: $clock, displayedComponents: .hourAndMinute)
        .datePickerStyle(.field)
      if let preview {
        Text("New stop " + day(preview)).foregroundStyle(Color.detail)
      } else {
        Text("This local time does not exist.").foregroundStyle(PortStyle.danger.ink)
      }
    }
  }
}
