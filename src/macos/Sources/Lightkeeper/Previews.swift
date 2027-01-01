import SwiftUI

func previewRepository() throws -> URL {
  var folder = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
  while !FileManager.default.fileExists(atPath: folder.appendingPathComponent("Package.swift").path) {
    let parent = folder.deletingLastPathComponent()
    guard parent.path != folder.path else { throw CocoaError(.fileNoSuchFile) }
    folder = parent
  }
  return folder.deletingLastPathComponent().deletingLastPathComponent()
}

// Both Xcode previews and XCTest use the exact snapshot embedded in the Go demo.
extension Snapshot {
  static func example() throws -> Snapshot {
    let url = try previewRepository().appendingPathComponent("src/go/internal/demo/snapshot.json")
    return try decoder().decode(Snapshot.self, from: Data(contentsOf: url))
  }
}

#if DEBUG
@MainActor private func previewStore() -> Store {
  let store = Store(preview: try! Snapshot.example())
  store.navigation.section = .ports
  return store
}

#Preview("Menu") {
  MenuPanel(expanded: "demo-snowshift/5173").environmentObject(previewStore())
}

#Preview("Desktop") {
  Desktop(selected: "demo-snowshift/5173").frame(width: 1000, height: 610)
    .environmentObject(previewStore())
}
#endif
