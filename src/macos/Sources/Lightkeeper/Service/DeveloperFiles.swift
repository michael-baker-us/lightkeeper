import SwiftUI

struct DeveloperFile: Identifiable, Decodable {
  let path: String
  let tool: String
  let added: Bool
  let available: Bool
  var pinned: Bool?
  var isPinned: Bool { pinned == true }

  var id: String { path }
  var url: URL { URL(fileURLWithPath: path, isDirectory: false) }
  var name: String { (path as NSString).lastPathComponent }
  var location: String { (path as NSString).abbreviatingWithTildeInPath }
  var source: String { added ? "Added" : tool }
  func matches(_ query: String) -> Bool {
    query.isEmpty || location.localizedCaseInsensitiveContains(query)
      || path.localizedCaseInsensitiveContains(query) || source.localizedCaseInsensitiveContains(query)
  }
}

// Independent of the port service. Only check paths on demand, never on a scan.
@MainActor final class FileLibrary: ObservableObject {
  @Published var items: [DeveloperFile] = []
  @Published private(set) var busy = false
  @Published var error: String?
  @Published private(set) var choosing = false

  func load(_ change: [String] = [], onSuccess: (([DeveloperFile]) -> Void)? = nil) {
    guard !busy, !choosing else { return }
    busy = true
    error = nil
    DispatchQueue.global(qos: .userInitiated).async {
      let result = Result {
        let data = try WorkspaceClient.run(["files", "--json"] + change)
        return try JSONDecoder().decode([DeveloperFile].self, from: data)
      }
      DispatchQueue.main.async { [weak self] in
        guard let self else { return }
        self.busy = false
        switch result {
        case .success(let files):
          self.items = files
          onSuccess?(files)
        case .failure(let failure): self.error = failure.localizedDescription
        }
      }
    }
  }

  func choose(onSelection: @escaping ([DeveloperFile]) -> Void) {
    guard !choosing, !busy else { return }
    let panel = NSOpenPanel()
    panel.prompt = "Add to Files"
    panel.message = "Choose files to keep in Lightkeeper. Only their paths are saved."
    panel.showsHiddenFiles = true
    panel.canChooseDirectories = false
    panel.canChooseFiles = true
    panel.allowsMultipleSelection = true
    panel.resolvesAliases = false
    choosing = true
    NSApp.activate(ignoringOtherApps: true)
    panel.begin { [weak self] response in
      guard let self else { return }
      self.choosing = false
      if response == .OK {
        let paths = panel.urls.map(\.path)
        self.load(["add"] + paths) { files in
          let selected = Set(paths)
          onSelection(files.filter { selected.contains($0.path) })
        }
      }
    }
  }

  static let editors = [
    ("VS Code", "com.microsoft.VSCode"), ("Cursor", "com.todesktop.230313mzl4w4u92"),
    ("Zed", "dev.zed.Zed"), ("Sublime Text", "com.sublimetext.4"), ("TextEdit", "com.apple.TextEdit")
  ].compactMap { name, id in
    NSWorkspace.shared.urlForApplication(withBundleIdentifier: id).map { (name: name, url: $0) }
  }

  func edit(_ file: DeveloperFile, using editor: URL? = nil) {
    guard let editor = editor ?? Self.editors.first?.url else { error = "No text editor available."; return }
    guard (try? file.url.resolvingSymlinksInPath().resourceValues(forKeys: [.isRegularFileKey]).isRegularFile) == true
    else { error = "File unavailable. Refresh Files to check its location."; return }
    error = nil
    // Open explicitly in a text editor, including for executable scripts.
    NSWorkspace.shared.open([file.url], withApplicationAt: editor, configuration: .init()) { _, failure in
      if let failure { DispatchQueue.main.async { self.error = failure.localizedDescription } }
    }
  }
}
