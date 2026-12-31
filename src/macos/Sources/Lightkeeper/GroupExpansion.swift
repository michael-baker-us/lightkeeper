// The double chevron sets one default for both Mac views, including groups
// that haven't loaded yet. A single header only changes its own group.
struct GroupExpansion {
  enum Scope: Hashable {
    case projects(ProjectGrouping)
    case ports
    case files(FileGrouping)
  }

  private var expanded = true
  private var exceptions = [Scope: Set<String>]()

  subscript(scope: Scope, id: String) -> Bool {
    get {
      if scope == .projects(.none) || scope == .files(.none) { return true }
      return expanded != (exceptions[scope]?.contains(id) == true)
    }
    set {
      if newValue == expanded {
        exceptions[scope]?.remove(id)
      } else {
        exceptions[scope, default: []].insert(id)
      }
    }
  }

  mutating func setAll(expanded: Bool) {
    self.expanded = expanded
    exceptions.removeAll()
  }

  mutating func reveal(_ scope: Scope, ids: [String]) {
    for id in ids { self[scope, id] = true }
  }
}
