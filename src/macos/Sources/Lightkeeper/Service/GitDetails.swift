import Foundation

struct GitCommit: Decodable {
  let hash, subject, author: String
  let timestamp: TimeInterval
  var date: Date { Date(timeIntervalSince1970: timestamp) }

  func age(_ now: Date) -> String { date.age(at: now) }
}

extension Date {
  func age(at now: Date) -> String {
    let seconds = Int(now.timeIntervalSince(self))
    if seconds < 0 { return formatted(date: .abbreviated, time: .omitted) }
    if seconds < 60 { return "now" }
    if seconds < 3600 { return "\(seconds / 60)m ago" }
    if seconds < 86400 { return "\(seconds / 3600)h ago" }
    return "\(seconds / 86400)d ago"
  }
}

struct GitRemote: Decodable {
  let name, destination: String
  let web: String?
  let canFetch: Bool
}

struct GitLines: Decodable {
  let added, removed: Int
}

struct GitChange: Decodable {
  let path, code: String
  let openable: Bool
  let lines: GitLines?
  var modifiedAt: TimeInterval?
  var sizeBytes: Int64?

  func file(in root: String) -> URL? {
    guard openable, root.hasPrefix("/"), !path.hasPrefix("/"),
      !path.split(separator: "/").contains("..") else { return nil }
    let directory = URL(fileURLWithPath: root).resolvingSymlinksInPath()
    let url = directory.appendingPathComponent(path).resolvingSymlinksInPath()
    guard url.path.hasPrefix(directory.path + "/"),
      (try? url.resourceValues(forKeys: [.isRegularFileKey]).isRegularFile) == true else { return nil }
    return url
  }
}

struct GitDetails: Decodable {
  let branch: String
  let status: GitStatus
  let files: [GitChange]
  let commits: [GitCommit]
  let total: GitLines?
  let warning: String?

  static func demo(_ p: Project, status: GitStatus) -> Self {
    let files = [
      GitChange(path: "README.md", code: "M", openable: false, lines: GitLines(added: 12, removed: 4)),
      GitChange(path: "src/views/Overview.swift", code: "M", openable: false, lines: GitLines(added: 58, removed: 16)),
      GitChange(path: "tests/OverviewTests.swift", code: "?", openable: false, lines: nil, modifiedAt: status.lastEdit)
    ]
    return Self(branch: p.branch, status: status, files: status.changed == 0 ? [] : files,
      commits: [status.latest].compactMap { $0 }, total: status.changed == 0 ? nil : GitLines(added: 70, removed: 20), warning: "")
  }
}

enum GitDetailState {
  case loading, ready(GitDetails), failed(String)
}

extension Store {
  func loadGitDetails(_ p: Project) {
    guard let status = p.git, status.changeCount != nil, gitDetails[p.id] == nil else { return }
    if snapshot?.source == "demo" {
      gitDetails[p.id] = .ready(.demo(p, status: status))
      return
    }
    let generation = projectsUpdated
    gitDetails[p.id] = .loading
    DispatchQueue.global(qos: .userInitiated).async {
      let result = Result {
        let data = try WorkspaceClient.run(["git", "details", p.path, "--json"])
        return try JSONDecoder().decode(GitDetails.self, from: data)
      }
      DispatchQueue.main.async { [weak self] in
        guard let self, self.projectsUpdated == generation else { return }
        if self.gitDetails.count > 8, let old = self.gitDetails.keys.first(where: { $0 != p.id }) {
          self.gitDetails.removeValue(forKey: old)
        }
        switch result {
        case .success(let detail) where detail.branch == p.branch:
          self.gitDetails[p.id] = .ready(detail)
        case .success:
          self.gitDetails[p.id] = .failed("Branch changed. Refresh Projects.")
        case .failure(let error):
          self.gitDetails[p.id] = .failed(error.localizedDescription)
        }
      }
    }
  }
}
