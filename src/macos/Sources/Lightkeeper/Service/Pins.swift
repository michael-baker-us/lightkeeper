import SwiftUI

// Mirrors project.ListenerPin in the helper. A pin never holds a target ID
// or a revision that could authorize an action against a replacement process.
struct PortPin: Hashable, Decodable {
  let port: Int
  let project: String?
  let directory: String?
  let executable: String?

  init(_ row: Listener) {
    port = row.port
    project = row.target.projectRoot
    directory = project == nil ? row.target.cwd : nil
    executable = project == nil ? row.target.executable : nil
  }
}

extension Store {
  func loadPortPins(change: [String] = []) {
    guard snapshot?.source != "demo", !loadingPortPins else { return }
    loadingPortPins = true
    DispatchQueue.global(qos: .userInitiated).async {
      let result = Result {
        let data = try WorkspaceClient.run(["ports", "--json"] + (change.isEmpty ? ["pins"] : change))
        return try JSONDecoder().decode(Set<PortPin>.self, from: data)
      }
      DispatchQueue.main.async { [weak self] in
        guard let self else { return }
        self.loadingPortPins = false
        switch result {
        case .success(let pins): self.portPins = pins
        case .failure(let error): self.message = error.localizedDescription
        }
      }
    }
  }

  func togglePin(_ row: Listener) {
    if snapshot?.source == "demo" {
      let key = PortPin(row)
      if !portPins.insert(key).inserted { portPins.remove(key) }
    } else {
      loadPortPins(change: [row.pinned ? "unpin" : "pin", String(row.port), "--target", row.target.id])
    }
  }

  func togglePin(_ project: Project) {
    if snapshot?.source == "demo" {
      if let index = projects.firstIndex(where: { $0.path == project.path }) {
        projects[index].pinned.toggle()
      }
    } else {
      loadProjects(change: [project.pinned ? "unpin" : "pin", project.path])
    }
  }
}
