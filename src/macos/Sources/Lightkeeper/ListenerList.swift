import Foundation

enum Filter: String, CaseIterable {
  case all = "All"
  case timed = "Scheduled"
  case none = "No limit"
  case protected = "Protected"
  case pinned = "Pinned"
  func allows(_ row: Listener) -> Bool {
    let t = row.target
    switch self {
    case .all: return true
    case .pinned: return row.pinned
    case .timed: return t.schedule.deadline != nil
    case .none: return t.protectedReason == nil && t.schedule.mode == .none
    case .protected: return t.protectedReason != nil
    }
  }

  func matching(_ rows: [Listener], query: String) -> [Listener] {
    let text = query.trimmingCharacters(in: .whitespacesAndNewlines)
    if self == .all && text.isEmpty { return rows }
    return rows.filter { allows($0) && $0.matches(text) }
  }
}

enum Column: String, CaseIterable {
  case port = "Port"
  case owner = "Owner"
  case process = "Process"
  case rss = "Memory"
  case stop = "Stops"

  var size: CGFloat? {
    switch self {
    case .port: return 58
    case .owner: return nil
    case .process: return 103
    case .rss: return 76
    case .stop: return 100
    }
  }
}

extension Listener {
  var applicationGroupID: String? {
    guard target.protectedReason != nil, let id = target.applicationID, !id.isEmpty else { return nil }
    return "app:" + id
  }

  var groupID: String {
    if let applicationGroupID { return applicationGroupID }
    if let root = target.projectRoot, !root.isEmpty { return "repo:" + root }
    return "process:" + target.id
  }
}

// A disclosure row has no actionable listener. Only the visible children
// carry a process identity into Inspector and ScheduleEditor.
struct ListenerItem: Identifiable {
  let id: String
  let parent: String?
  let listener: Listener?
  let members: [Listener]
  let owner: String
  let ports: [Int]
  let pinned: Bool
  let processes: Int
  let bytes: UInt64?
  let partial: Bool
  let next: Schedule?
  let timed: Int
  let protected: Int

  init(_ row: Listener, parent: String? = nil) {
    id = row.id
    self.parent = parent
    listener = row
    pinned = row.pinned
    members = []
    owner = row.target.owner
    ports = [row.port]
    processes = 1
    bytes = row.target.rssBytes
    partial = bytes == nil
    next = row.target.schedule.deadline == nil ? nil : row.target.schedule
    timed = next == nil ? 0 : 1
    protected = row.target.protectedReason == nil ? 0 : 1
  }

  init(group rows: [Listener]) {
    precondition(rows.count > 1)
    let first = rows[0]
    id = first.groupID
    parent = nil
    listener = nil
    members = rows
    pinned = rows.contains(where: \.pinned)
    if first.applicationGroupID == nil, let root = first.target.projectRoot, !root.isEmpty {
      let name = (root as NSString).lastPathComponent
      owner =
        name.caseInsensitiveCompare(first.target.owner) == .orderedSame ? first.target.owner : name
    } else {
      owner = first.target.owner
    }
    ports = Set(rows.map(\.port)).sorted()
    var seen = Set<String>()
    let targets = rows.map(\.target).filter { seen.insert($0.id).inserted }
    processes = targets.count
    let values = targets.compactMap(\.rssBytes)
    bytes = values.isEmpty ? nil : values.reduce(0, +)
    partial = values.count != targets.count
    let schedules = targets.map(\.schedule).filter { $0.deadline != nil }
    next = schedules.min { ($0.deadline ?? .distantFuture) < ($1.deadline ?? .distantFuture) }
    timed = schedules.count
    protected = targets.filter { $0.protectedReason != nil }.count
  }

  var memory: String { bytes.map { "\($0 >> 20) MiB" + (partial ? "+" : "") } ?? "—" }
  var groupSymbol: String {
    if members.first?.applicationGroupID != nil { return "macwindow" }
    return members.first?.target.projectRoot?.isEmpty == false ? "folder" : "cpu"
  }

  var groupSource: String? {
    guard let first = members.first else { return nil }
    if first.applicationGroupID != nil {
      let pids = Set(members.map(\.target.pid)).sorted().map(String.init)
      return (pids.count == 1 ? "PID " : "PIDs ") + pids.joined(separator: ", ")
    }
    let target = first.target
    return target.projectRoot ?? "\(target.executable ?? "Process") · PID \(target.pid)"
  }
  var portCount: String { "\(ports.count) port\(ports.count == 1 ? "" : "s")" }
  var summary: String {
    "\(portCount) · \(processes) process\(processes == 1 ? "" : "es")"
  }

  func before(_ other: Self, by column: Column) -> Bool {
    switch column {
    case .port: break
    case .owner:
      let order = owner.localizedCaseInsensitiveCompare(other.owner)
      if order != .orderedSame { return order == .orderedAscending }
    case .process:
      let a = listener?.target.executable ?? owner
      let b = other.listener?.target.executable ?? other.owner
      let order = a.localizedCaseInsensitiveCompare(b)
      if order != .orderedSame { return order == .orderedAscending }
    case .rss:
      if bytes != other.bytes {
        guard let bytes else { return true }
        guard let rhs = other.bytes else { return false }
        return bytes < rhs
      }
    case .stop:
      if next?.deadline != other.next?.deadline {
        return (next?.deadline ?? .distantFuture) < (other.next?.deadline ?? .distantFuture)
      }
    }
    return (ports[0], id) < (other.ports[0], other.id)
  }
}

enum PortGrouping: String, CaseIterable {
  case none = "None", project = "Project"
}

struct DisplayOptions {
  var grouped = true
  var grouping: PortGrouping {
    get { grouped ? .project : .none }
    set { grouped = newValue == .project }
  }
  var fullProcess = false
  var showProtected = false
  var column = Column.port
  var ascending = true

  mutating func selectHeader(_ value: Column) {
    if value == column { ascending.toggle() }
    else { column = value }
  }

  func items(_ rows: [Listener], isExpanded: (String) -> Bool) -> [ListenerItem] {
    func ordered(_ a: ListenerItem, _ b: ListenerItem) -> Bool {
      if a.pinned != b.pinned { return a.pinned }
      if column == .rss, (a.bytes == nil) != (b.bytes == nil) { return a.bytes != nil }
      if column == .stop, (a.next == nil) != (b.next == nil) { return a.next != nil }
      return ascending ? a.before(b, by: column) : b.before(a, by: column)
    }
    if !grouped { return rows.map { ListenerItem($0) }.sorted(by: ordered) }
    let groups = Dictionary(grouping: rows, by: \.groupID)
    let headers = groups.values.map { members in
      members.count == 1 ? ListenerItem(members[0]) : ListenerItem(group: members)
    }.sorted(by: ordered)
    var result = [ListenerItem]()
    for item in headers {
      result.append(item)
      if item.listener == nil && isExpanded(item.id) {
        result += item.members.map { ListenerItem($0, parent: item.id) }.sorted(by: ordered)
      }
    }
    return result
  }
}
