import Foundation

enum FileSort: String, CaseIterable {
  case original = "Default", name = "Name", folder = "Folder", tool = "Tool", source = "Source"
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
}

struct FileDisplay: Equatable {
  var column = FileSort.original
  var ascending = true
  var grouping = FileGrouping.tool

  private var sortGrouping: FileGrouping {
    switch column {
    case .original, .name: return .none
    case .folder: return .folder
    case .tool: return .tool
    case .source: return .source
    }
  }

  func sections(_ files: [DeveloperFile]) -> [FileSection] {
    // The helper's default order keeps custom shortcuts first, in the order added.
    var ordered = files
    if column != .original {
      let field = sortGrouping
      ordered.sort { a, b in
        if field != .none {
          let order = field.key(a).localizedStandardCompare(field.key(b))
          if order != .orderedSame { return order == .orderedAscending }
        }
        let name = a.name.localizedStandardCompare(b.name)
        return name == .orderedSame ? a.path < b.path : name == .orderedAscending
      }
    }
    if !ascending { ordered.reverse() }
    if grouping == .none { return [FileSection(id: "", items: ordered)] }
    let groups = Dictionary(grouping: ordered, by: grouping.key)
    var keys = groups.keys.sorted {
      let order = $0.localizedStandardCompare($1)
      return order == .orderedSame ? $0 < $1 : order == .orderedAscending
    }
    if !ascending && sortGrouping == grouping { keys.reverse() }
    return keys.map { FileSection(id: $0, items: groups[$0] ?? []) }
  }
}
