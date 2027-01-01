import Foundation

enum FileSort: String, CaseIterable {
  case name = "Name", folder = "Folder", tool = "Tool", source = "Source", modified = "Modified", size = "Size"

  func key(_ file: DeveloperFile) -> String {
    switch self {
    case .name, .modified, .size: return file.name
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

  // This value is constant for every row in a group.
  var redundantSort: FileSort? {
    switch self {
    case .folder: return .folder
    case .tool: return .tool
    case .source: return .source
    case .none: return nil
    }
  }

  func key(_ file: DeveloperFile) -> String {
    switch self {
    case .none: return ""
    case .folder: return file.folder
    case .tool: return file.toolGroup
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
  var column = FileSort.name
  var ascending = true
  var grouping = FileGrouping.tool

  var sortOptions: [FileSort] {
    FileSort.allCases.filter { $0 != grouping.redundantSort }
  }

  // Keep the user's preference when a grouping temporarily makes it redundant.
  var activeColumn: FileSort {
    get { column == grouping.redundantSort ? .name : column }
    set { column = newValue }
  }

  func sections(_ files: [DeveloperFile]) -> [FileSection] {
    let field = activeColumn
    let ordered = files.sorted { lhs, rhs in
      if lhs.isPinned != rhs.isPinned { return lhs.isPinned }
      let (a, b) = ascending ? (lhs, rhs) : (rhs, lhs)
      if field == .modified {
        if (lhs.modifiedAt == nil) != (rhs.modifiedAt == nil) { return lhs.modifiedAt != nil }
        if let left = a.modifiedAt, let right = b.modifiedAt, left != right { return left < right }
      } else if field == .size {
        if (lhs.sizeBytes == nil) != (rhs.sizeBytes == nil) { return lhs.sizeBytes != nil }
        if let left = a.sizeBytes, let right = b.sizeBytes, left != right { return left < right }
      }
      let order = field.key(a).localizedStandardCompare(field.key(b))
      if order != .orderedSame { return order == .orderedAscending }
      if field != .name && field != .modified && field != .size {
        let name = a.name.localizedStandardCompare(b.name)
        if name != .orderedSame { return name == .orderedAscending }
      }
      return a.path < b.path
    }
    if grouping == .none { return [FileSection(id: "", items: ordered)] }

    // A visible pin promotes its group. Other row values never move the heading.
    let groups = Dictionary(grouping: ordered, by: grouping.key)
    return groups.map { FileSection(id: $0.key, items: $0.value) }.sorted { a, b in
      let direction: ComparisonResult = ascending ? .orderedAscending : .orderedDescending
      if a.hasPins != b.hasPins { return a.hasPins }
      let title = a.id.localizedStandardCompare(b.id)
      if title != .orderedSame { return title == direction }
      return ascending ? a.id < b.id : a.id > b.id
    }
  }
}
