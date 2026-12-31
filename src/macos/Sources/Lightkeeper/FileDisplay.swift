import Foundation

enum FileSort: String, CaseIterable {
  case original = "Default", name = "Name", folder = "Folder", tool = "Tool", source = "Source"

  func key(_ file: DeveloperFile) -> String {
    switch self {
    case .original: return ""
    case .name: return file.name
    case .folder: return FileGrouping.folder.key(file)
    case .tool: return FileGrouping.tool.key(file)
    case .source: return FileGrouping.source.key(file)
    }
  }
}

enum FileGrouping: String, CaseIterable {
  case none = "None", folder = "Folder", tool = "Tool", source = "Source"

  var symbol: String {
    switch self {
    case .folder: return "folder"
    case .tool: return "wrench"
    case .source: return "tray"
    case .none: return ""
    }
  }

  func key(_ file: DeveloperFile) -> String {
    switch self {
    case .none: return ""
    case .folder: return (file.path as NSString).deletingLastPathComponent
    case .tool: return file.source
    case .source: return file.added ? "Added" : "Detected"
    }
  }
}

struct FileSection: Identifiable {
  let id: String
  let items: [DeveloperFile]
  var hasPins: Bool { items.first?.isPinned == true }
}

struct FileDisplay: Equatable {
  var column = FileSort.original
  var ascending = true
  var grouping = FileGrouping.tool

  func sections(_ files: [DeveloperFile]) -> [FileSection] {
    // Default uses the helper's stable order within each set of rows.
    var ordered = files
    if column == .original && !ascending { ordered.reverse() }
    ordered.sort { lhs, rhs in
      if lhs.isPinned != rhs.isPinned { return lhs.isPinned }
      if column == .original { return false }
      let (a, b) = ascending ? (lhs, rhs) : (rhs, lhs)
      let order = column.key(a).localizedStandardCompare(column.key(b))
      if order != .orderedSame { return order == .orderedAscending }
      if column != .name {
        let name = a.name.localizedStandardCompare(b.name)
        if name != .orderedSame { return name == .orderedAscending }
      }
      return a.path < b.path
    }
    if grouping == .none { return [FileSection(id: "", items: ordered)] }

    // The leading row determines both pin priority and the group sort value.
    // Default and equal values fall back to the heading, even when collapsed.
    let groups = Dictionary(grouping: ordered, by: grouping.key)
    return groups.map { FileSection(id: $0.key, items: $0.value) }.sorted { a, b in
      let direction: ComparisonResult = ascending ? .orderedAscending : .orderedDescending
      if a.hasPins != b.hasPins { return a.hasPins }
      if column != .original, let first = a.items.first, let second = b.items.first {
        let order = column.key(first).localizedStandardCompare(column.key(second))
        if order != .orderedSame { return order == direction }
      }
      let title = a.id.localizedStandardCompare(b.id)
      if title != .orderedSame { return title == direction }
      return ascending ? a.id < b.id : a.id > b.id
    }
  }
}
