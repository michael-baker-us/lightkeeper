import SwiftUI

@MainActor final class Store: ObservableObject {
  let files = FileLibrary()
  @Published var groupExpansion = GroupExpansion()
  @Published var portPins: Set<PortPin> = []
  @Published var loadingPortPins = false
  @Published var display = DisplayOptions()
  @Published var projectDisplay = ProjectDisplay()
  @Published var fileDisplay = FileDisplay()
  @Published var projects: [Project] = []
  @Published var projectPreferencesLoaded = false
  @Published var hiddenProjects = Set<String>()
  @Published var hiddenFolders = Set<String>()
  @Published var showHiddenProjects = false
  @Published var searchFolders: [String] = []
  @Published var excludedFolders: [String] = []
  @Published var automaticFolders = true
  @Published var loadingProjects = false
  @Published var projectError: String?
  @Published var gitDetails = [String: GitDetailState]()
  @Published var projectsUpdated: Date?
  @Published var projectSizes = [String: ProjectSizeResult]()
  @Published var measuringProject: String?
  @Published var navigation = WorkspaceNavigation()
  @Published var inspectionRequest: Listener.ID?
  @Published var snapshot: Snapshot?
  @Published var connected = false
  @Published var message = ""
  @Published var writing = false
  @Published private var sendingStopID: String?
  @Published var session = 0
  private var current: Socket?
  private var retry: Task<Void, Never>?
  private var delay: UInt64 = 1
  private var windows = Set<String>()
  var usable: Bool { connected && snapshot?.partial == false && !writing }
  private var visibleSnapshot: Snapshot? {
    guard !display.showProtected, var visible = snapshot else { return snapshot }
    visible.targets.removeAll { $0.protectedReason != nil }
    return visible
  }
  var rows: [Listener] {
    var rows = visibleSnapshot?.rows ?? []
    if !portPins.isEmpty {
      for index in rows.indices { rows[index].pinned = portPins.contains(PortPin(rows[index])) }
    }
    return rows
  }
  func toggleProtectedPorts() {
    display.showProtected.toggle()
    if navigation.portFilter == .protected || (display.showProtected && navigation.portFilter != .pinned) {
      navigation.portFilter = .all
    }
  }

  // Follow a project’s port without discarding filters that already include it.
  func revealPort(_ row: Listener) {
    let query = navigation.portQuery.trimmingCharacters(in: .whitespacesAndNewlines)
    if !row.matches(query) { navigation.portQuery = "" }
    if !navigation.portFilter.allows(row) { navigation.portFilter = .all }
    if display.grouped { groupExpansion[.ports, row.groupID] = true }
    navigation.section = .ports
  }

  var portCount: Int? { visibleSnapshot?.count }
  var protectedPortCount: Int {
    guard let snapshot else { return 0 }
    return Set(snapshot.targets.lazy.filter { $0.protectedReason != nil }.flatMap(\.ports)).count
  }
  var now: Date { snapshot?.source == "demo" ? snapshot!.capturedAt : Date() }
  init(preview: Snapshot? = nil) {
    if let preview {
      snapshot = preview
      connected = true
    } else {
      connect()
      // Warm the path cache without checking Git status or waiting for the service.
      // Opening the workspace retries and reports any error to the user.
      DispatchQueue.global(qos: .utility).async {
        _ = try? WorkspaceClient.run(["folders", "index"])
      }
    }
  }
  func visible(_ key: String, _ value: Bool) {
    let hidden = windows.isEmpty
    if value { windows.insert(key) } else { windows.remove(key) }
    if hidden != windows.isEmpty { connect() }
  }
  func connect() {
    guard snapshot?.source != "demo" else { return }
    retry?.cancel()
    current?.cancel()
    let channel = Socket()
    current = channel
    let request = Request(op: "subscribe", visible: !windows.isEmpty)
    DispatchQueue.global(qos: .utility).async { [weak self] in
      defer { channel.close() }
      do {
        try channel.open(request)
        var id: String? = request.id
        while true {
          let s = try channel.read(Snapshot.self, id: id)
          guard s.source == "live", s.schema == 1 else { throw Failure.offline }
          id = nil
          DispatchQueue.main.async { [weak self] in
            guard let self, self.current === channel else { return }
            if let old = self.snapshot, old.notice != s.notice { self.message = "" }
            self.snapshot = s
            self.connected = true
            self.delay = 1
          }
        }
      } catch {
        DispatchQueue.main.async { [weak self] in
          guard let self, self.current === channel else { return }
          if self.connected { self.session += 1 }
          self.connected = false
          let seconds = self.delay
          self.delay = min(30, seconds * 2)
          self.retry = Task {
            try? await Task.sleep(nanoseconds: seconds * 1_000_000_000)
            if !Task.isCancelled { self.connect() }
          }
        }
      }
    }
  }
  // The request and its service acknowledgment share one indicator. Only
  // listeners in this scan can keep it visible, even with an older service.
  var activeStops: [StopProgress] {
    guard connected, let snapshot else { return [] }
    var stops = snapshot.stopping ?? []
    if let id = sendingStopID, !stops.contains(where: { $0.target == id }),
      let target = snapshot.targets.first(where: { $0.id == id })
    {
      stops.append(StopProgress(target: id, owner: target.owner, scope: target.scope))
    }
    return stops.filter { stop in snapshot.targets.contains { $0.id == stop.target } }
  }

  func isStopping(_ id: String) -> Bool {
    activeStops.contains { $0.target == id }
  }

  func apply(_ request: Request) {
    guard usable, snapshot?.source == "live",
      let t = snapshot?.targets.first(where: { $0.id == request.target }),
      t.revision == request.ifRevision, t.protectedReason == nil
    else {
      message = "Review the current listener before applying."
      return
    }
    guard !isStopping(t.id) else { return }
    writing = true
    if request.op == "stop" {
      message = ""
      sendingStopID = t.id
    }
    DispatchQueue.global(qos: .userInitiated).async {
      let channel = Socket()
      let result = Result {
        try channel.open(request)
        return try channel.read(Receipt.self, id: request.id)
      }
      DispatchQueue.main.async { [weak self] in
        self?.sendingStopID = nil
        self?.writing = false
        switch result {
        case .success:
          self?.message = request.op == "stop" ? "" : "Schedule updated"
        case .failure(let e):
          self?.message = e.localizedDescription
          self?.connect()
        }
      }
    }
  }
}
