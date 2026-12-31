import Foundation

enum GitGroup: String, CaseIterable {
  case conflicts = "Conflicts", changed = "Changed", clean = "Clean"
  case unchecked = "Not checked", unavailable = "Unavailable", local = "Local folders"

  var symbol: String {
    switch self {
    case .conflicts: return "exclamationmark.triangle"
    case .changed: return "pencil.circle"
    case .clean: return "checkmark.circle"
    case .unchecked: return "questionmark.circle"
    case .unavailable: return "exclamationmark.circle"
    case .local: return "folder"
    }
  }
}

extension Project {
  var gitGroup: GitGroup {
    guard let git else { return .local }
    if git.pending == true { return .unchecked }
    if git.error != nil { return .unavailable }
    if git.conflicts > 0 { return .conflicts }
    return git.changed > 0 ? .changed : .clean
  }

  var folder: String { (path as NSString).deletingLastPathComponent }
  var priority: Int { pinned ? 0 : ports.isEmpty ? 2 : 1 }
}

enum ProjectSort: String, CaseIterable {
  case priority = "Priority", name = "Name", folder = "Folder", branch = "Branch"
  case ports = "Ports", memory = "Memory", changes = "Changes", activity = "Last activity"

  private func before(_ a: Project, _ b: Project) -> Bool {
    switch self {
    case .priority:
      if a.priority != b.priority { return a.priority < b.priority }
    case .name: break
    case .folder:
      let order = a.folder.localizedStandardCompare(b.folder)
      if order != .orderedSame { return order == .orderedAscending }
    case .branch:
      let order = a.branch.localizedStandardCompare(b.branch)
      if order != .orderedSame { return order == .orderedAscending }
    case .ports:
      if a.ports.count != b.ports.count { return a.ports.count < b.ports.count }
    case .activity:
      if let lhs = a.git?.latest?.timestamp, let rhs = b.git?.latest?.timestamp, lhs != rhs { return lhs < rhs }
    case .changes:
      if let lhs = a.git?.changeCount, let rhs = b.git?.changeCount, lhs != rhs { return lhs < rhs }
    case .memory:
      if let lhs = a.rssBytes, let rhs = b.rssBytes, lhs != rhs { return lhs < rhs }
    }
    let order = a.name.localizedStandardCompare(b.name)
    return order == .orderedSame ? a.path < b.path : order == .orderedAscending
  }

  func precedes(_ a: Project, _ b: Project, ascending: Bool) -> Bool {
    // Missing values always follow known ones, even in descending order.
    if self == .activity, (a.git?.latest == nil) != (b.git?.latest == nil) {
      return a.git?.latest != nil
    }
    if self == .changes, (a.git?.changeCount == nil) != (b.git?.changeCount == nil) {
      return a.git?.changeCount != nil
    }
    if self == .memory, (a.rssBytes == nil) != (b.rssBytes == nil) { return a.rssBytes != nil }
    if self == .branch, a.branch.isEmpty != b.branch.isEmpty { return !a.branch.isEmpty }
    return ascending ? before(a, b) : before(b, a)
  }
}

enum ProjectGrouping: String, CaseIterable {
  case none = "None", folder = "Folder", activity = "Activity", branch = "Branch", gitStatus = "Git status"

  func key(_ project: Project) -> String {
    switch self {
    case .none: return ""
    case .folder: return project.folder
    case .activity: return project.ports.isEmpty ? "Idle" : "Running"
    case .branch: return project.branch
    case .gitStatus: return project.gitGroup.rawValue
    }
  }
}

struct ProjectSection: Identifiable {
  let id: String
  let title: String
  let items: [Project]
  var running: Int { items.filter { !$0.ports.isEmpty }.count }
}

struct ProjectDisplay: Equatable {
  var column = ProjectSort.priority
  var ascending = true
  var grouping = ProjectGrouping.none

  func sections(_ projects: [Project]) -> [ProjectSection] {
    let sorted = projects.sorted { column.precedes($0, $1, ascending: ascending) }
    if grouping == .none { return [ProjectSection(id: "", title: "", items: sorted)] }
    let groups = Dictionary(grouping: sorted, by: grouping.key)
    let reverse = !ascending && ((grouping == .folder && column == .folder)
      || (grouping == .branch && column == .branch))
    let keys = grouping == .gitStatus
      ? GitGroup.allCases.map(\.rawValue).filter { groups[$0] != nil }
      : groups.keys.sorted { a, b in
      if grouping == .activity { return a == "Running" && b == "Idle" }
      if a.isEmpty || b.isEmpty { return !a.isEmpty }
      let order = a.localizedStandardCompare(b)
      if order == .orderedSame { return a < b }
      return order == (reverse ? .orderedDescending : .orderedAscending)
    }
    return keys.map { key in
      let title = grouping == .folder ? (key as NSString).abbreviatingWithTildeInPath
        : key.isEmpty ? "No branch" : key
      return ProjectSection(id: key, title: title, items: groups[key] ?? [])
    }
  }
}
