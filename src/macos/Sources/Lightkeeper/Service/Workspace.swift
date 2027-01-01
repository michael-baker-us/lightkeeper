import SwiftUI

enum SectionMode: String, CaseIterable {
  case projects = "Projects"
  case ports = "Ports"
  case files = "Files"

  var searchPrompt: String {
    switch self {
    case .projects: return "Project, branch or port"
    case .ports: return "Port, repo or process"
    case .files: return "File, tool or path"
    }
  }
}

struct GitStatus: Decodable {
  let upstream: String
  let ahead, behind, changed, staged, modified, untracked, conflicts: Int
  let error: String?
  var pending: Bool?
  var missingUpstream: Bool?
  var latest: GitCommit?
  var remote: GitRemote?
  var lastEdit: TimeInterval?

  static let refreshNeeded = GitStatus(upstream: "", ahead: 0, behind: 0, changed: 0, staged: 0,
    modified: 0, untracked: 0, conflicts: 0, error: "Refresh Git")

  var changeCount: Int? { pending == true || error != nil ? nil : changed }

  var summary: String {
    if pending == true { return "Not checked" }
    if let error { return error }
    if conflicts > 0 { return "\(conflicts) conflicted" }
    return changed == 0 ? "Clean" : "\(changed) change\(changed == 1 ? "" : "s")"
  }

  var color: Color {
    if pending == true || error != nil { return .detail }
    if conflicts > 0 { return PortStyle.danger.ink }
    return changed > 0 ? PortStyle.protected.ink : PortStyle.unlimited.ink
  }
}

struct Project: Decodable, Identifiable {
  let name, path, branch: String
  var pinned: Bool
  var git: GitStatus?
  let ports: [Int]
  let processes: Int
  let rssBytes: UInt64?
  var discovered: Bool?
  var id: String { path }
  var upstreamLabel: String {
    guard let git, git.error == nil, git.pending != true else { return "—" }
    return git.upstream.isEmpty ? "No upstream" : git.upstream
  }
  var memory: String { rssBytes.map { "\($0 >> 20) MiB" } ?? "—" }
  var portCount: String { ports.isEmpty ? "Idle" : "\(ports.count) port\(ports.count == 1 ? "" : "s")" }
  func matches(_ text: String) -> Bool {
    text.isEmpty || [name, path, branch, git?.upstream ?? "", git?.summary ?? "",
      git?.latest?.subject ?? "", git?.latest?.author ?? ""]
      .contains { $0.localizedCaseInsensitiveContains(text) }
      || ports.contains { ":\($0)".contains(text) }
  }
  func includes(_ row: Listener) -> Bool {
    (row.target.projectRoot ?? row.target.cwd) == path
  }
}

struct WorkspaceSnapshot: Decodable {
  let projects: [Project]
  let folders, exclusions: [String]
  let automatic: Bool
  let hidden, hiddenFolders: [String]
}

// The embedded CLI keeps discovery, pin writes and Git parsing in one place.
// It exits after each request. No process is started by a port refresh.
enum WorkspaceClient {
  // Bundle.main retains its launch path. A file reference follows the app if
  // its enclosing folder is renamed, without searching PATH for another CLI.
  struct BundledHelper {
    private let launchURL: URL
    private let reference: CFURL?

    init(bundleURL: URL) {
      launchURL = bundleURL
      reference = CFURLCreateFileReferenceURL(nil, bundleURL as CFURL, nil)?.takeRetainedValue()
    }

    func executable() throws -> URL {
      let bundle = reference.flatMap {
        CFURLCreateFilePathURL(nil, $0, nil)?.takeRetainedValue() as URL?
      } ?? launchURL
      let url = bundle.appendingPathComponent("Contents/Helpers/lightkeeper")
      guard FileManager.default.isExecutableFile(atPath: url.path) else {
        throw Failure(message: "Lightkeeper helper unavailable. Reopen Lightkeeper or reinstall the app.")
      }
      return url
    }
  }

  private static let bundled = BundledHelper(bundleURL: Bundle.main.bundleURL)

  static func run(_ args: [String], helper: URL? = nil) throws -> Data {
    let process = Process()
    let output = Pipe()
    process.executableURL = try helper ?? bundled.executable()
    process.arguments = args
    process.standardInput = FileHandle.nullDevice
    process.standardOutput = output
    let errors = Pipe()
    process.standardError = errors
    try process.run()
    let data = output.fileHandleForReading.readDataToEndOfFile()
    process.waitUntilExit()
    guard process.terminationStatus == 0 else {
      let reason = String(decoding: errors.fileHandleForReading.readDataToEndOfFile(), as: UTF8.self)
      throw Failure(message: reason.trimmingCharacters(in: .whitespacesAndNewlines))
    }
    return data
  }
}

extension Store {
  // Reuse the subscription for changing ports and memory. Git only runs
  // when opening the workspace or explicitly refreshing it.
  func hiddenFolder(containing path: String) -> String? {
    guard !hiddenFolders.isEmpty else { return nil }
    var current = path
    while !current.isEmpty && current != "/" {
      if hiddenFolders.contains(current) { return current }
      current = (current as NSString).deletingLastPathComponent
    }
    return nil
  }

  func isHidden(_ project: Project) -> Bool {
    hiddenProjects.contains(project.path) || hiddenFolder(containing: project.path) != nil
  }

  func projectList(query: String = "") -> (matches: [Project], hiddenCount: Int) {
    var count = 0
    let matches = workspaceProjects.filter { project in
      if isHidden(project) {
        count += 1
        if !showHiddenProjects { return false }
      }
      return project.matches(query)
    }
    return (matches, count)
  }

  private var workspaceProjects: [Project] {
    guard projectPreferencesLoaded || snapshot?.source == "demo" else { return [] }
    guard connected, snapshot?.partial == false else { return projects }
    let groups = Dictionary(grouping: rows) { row in
      row.target.projectRoot ?? (row.target.protectedReason == nil ? row.target.cwd : nil) ?? ""
    }
    let known = Set(projects.map(\.path))
    let newProjects = groups.keys.sorted().compactMap { path -> Project? in
      guard !known.contains(path), !path.isEmpty, path != "/",
        let target = groups[path]?.first?.target else { return nil }
      return Project(name: (path as NSString).lastPathComponent, path: path,
        branch: target.branch ?? "", pinned: false, git: target.projectRoot == nil ? nil : .refreshNeeded,
        ports: [], processes: 0, rssBytes: nil)
    }
    return (projects + newProjects).compactMap { item in
      let members = groups[item.path] ?? []
      guard !members.isEmpty || item.pinned || item.discovered == true else { return nil }
      var seen = Set<String>()
      let targets = members.map(\.target).filter { seen.insert($0.id).inserted }
      let rss = targets.compactMap(\.rssBytes)
      let activeBranch = targets.first?.branch ?? item.branch
      let status = activeBranch == item.branch ? item.git : .refreshNeeded
      return Project(name: item.name, path: item.path, branch: activeBranch, pinned: item.pinned,
        git: status, ports: Set(members.map(\.port)).sorted(), processes: targets.count,
        rssBytes: rss.isEmpty ? nil : rss.reduce(0, +), discovered: item.discovered)
    }
  }

  func loadProjects(change: [String] = []) {
    guard snapshot?.source != "demo", !loadingProjects else { return }
    loadingProjects = true
    projectError = nil
    let showProtected = display.showProtected
    let reveal = showHiddenProjects
    DispatchQueue.global(qos: .userInitiated).async {
      let result = Result {
        if !change.isEmpty { _ = try WorkspaceClient.run(change) }
        // The workspace payload includes local folders as well as checked worktrees.
        var args = ["git", "--json", "--workspace"]
        if !showProtected { args.append("--hide-protected") }
        if reveal { args.append("--show-hidden") }
        return try JSONDecoder().decode(WorkspaceSnapshot.self, from: WorkspaceClient.run(args))
      }
      DispatchQueue.main.async { [weak self] in
        guard let self else { return }
        self.loadingProjects = false
        switch result {
        case .success(let workspace):
          if showProtected != self.display.showProtected
            || reveal != self.showHiddenProjects {
            self.loadProjects()
            return
          }
          self.hiddenProjects = Set(workspace.hidden)
          self.hiddenFolders = Set(workspace.hiddenFolders)
          self.projectPreferencesLoaded = true
          if workspace.hidden.isEmpty && workspace.hiddenFolders.isEmpty { self.showHiddenProjects = false }
          self.searchFolders = workspace.folders
          self.excludedFolders = workspace.exclusions
          self.automaticFolders = workspace.automatic
          self.gitDetails.removeAll()
          self.projects = workspace.projects
          self.projectsUpdated = Date()
        case .failure(let error):
          self.projectError = error.localizedDescription
        }
      }
    }
  }

  func toggleHidden(_ project: Project) {
    let hidden = hiddenProjects.contains(project.path)
    if snapshot?.source == "demo" {
      if hidden { hiddenProjects.remove(project.path) } else { hiddenProjects.insert(project.path) }
      if hiddenProjects.isEmpty && hiddenFolders.isEmpty { showHiddenProjects = false }
    } else {
      loadProjects(change: [hidden ? "unhide" : "hide", project.path])
    }
  }

  func setFolderHidden(_ path: String, hidden: Bool) {
    if snapshot?.source == "demo" {
      if hidden { hiddenFolders.insert(path) } else { hiddenFolders.remove(path) }
      if hiddenProjects.isEmpty && hiddenFolders.isEmpty { showHiddenProjects = false }
    } else {
      loadProjects(change: ["folders", hidden ? "hide" : "unhide", path])
    }
  }

  enum FolderAction { case pin, search, exclude, hide }

  func chooseProject(action: FolderAction = .pin) {
    let panel = NSOpenPanel()
    panel.canChooseDirectories = true
    panel.canChooseFiles = false
    panel.allowsMultipleSelection = false
    let command: [String]
    switch action {
    case .pin:
      panel.prompt = "Add project"
      panel.message = "Choose a Git working directory to pin to the top of Projects."
      command = ["pin"]
    case .search:
      panel.prompt = "Add search folder"
      panel.message = "Look for Git repositories inside this folder and its subfolders."
      command = ["folders", "add"]
    case .hide:
      panel.prompt = "Hide folder"
      panel.message = "Hide projects here and in subfolders from Projects. Ports stay visible."
      command = ["folders", "hide"]
    case .exclude:
      panel.prompt = "Exclude folder"
      panel.message = "Skip this folder and its subfolders in scans. Pinned and running projects stay visible."
      command = ["folders", "exclude"]
    }
    NSApp.activate(ignoringOtherApps: true)
    panel.begin { [weak self] response in
      if response == .OK, let path = panel.url?.path {
        self?.loadProjects(change: command + [path])
      }
    }
  }
}
