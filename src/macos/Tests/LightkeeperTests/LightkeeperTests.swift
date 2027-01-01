import SwiftUI
import XCTest

@testable import Lightkeeper

final class LightkeeperTests: XCTestCase {
  private func multiPortSnapshot() throws -> Snapshot {
    let s = try Snapshot.example()
    let t = s.rows[1].target
    let worker = Target(
      id: "worker", revision: 1, pid: 8442, owner: "Snowshift",
      executable: "snowshift-background-worker-service", command: nil, cwd: nil,
      projectRoot: t.projectRoot, branch: t.branch, startedAt: t.startedAt, rssBytes: 96 << 20,
      protectedReason: nil,
      endpoints: [4100, 4101].map { Endpoint(address: "127.0.0.1", port: $0) },
      web: nil, schedule: Schedule(mode: .none))
    return Snapshot(
      schema: 1, source: "demo", sequence: 1, capturedAt: s.capturedAt,
      partial: false, targets: s.targets + [worker], notice: nil)
  }

  private func protectedAppSnapshot() throws -> Snapshot {
    var s = try Snapshot.example()
    s.targets = []
    for index in 0..<6 {
      let ports = index < 3 ? [4100 + index, 4200 + index] : [4100 + index]
      let endpoints = ports.map { Endpoint(address: "127.0.0.1", port: $0) }
      s.targets.append(Target(
        id: "helper-\(index)", revision: 1, pid: 10000 + index, owner: "Visual Studio Code",
        executable: index == 5 ? "Code Helper" : "Code Helper (Plugin)", command: nil,
        cwd: "/", projectRoot: index == 0 ? "/dev/site" : nil, branch: nil,
        startedAt: nil, rssBytes: 32 << 20, protectedReason: "shared", applicationID: "editor",
        endpoints: endpoints, web: nil, schedule: Schedule(mode: .none)))
    }
    return s
  }

  @MainActor func testProcessUptime() {
    XCTAssertEqual(ProcessUptime.label(-1), "0s")
    XCTAssertEqual(ProcessUptime.label(59.9), "59s")
    XCTAssertEqual(ProcessUptime.label(60), "1m")
    XCTAssertEqual(ProcessUptime.label(3600), "1h")
    XCTAssertEqual(ProcessUptime.label(4680), "1h 18m")
    XCTAssertEqual(ProcessUptime.label(86_400), "1d")
    XCTAssertEqual(ProcessUptime.label(185_000), "2d 3h")
    XCTAssertEqual(ProcessUptime.label(105 * 86_400 + 3600), "105d")
  }

  func testProtectedAppGrouping() throws {
    var s = try protectedAppSnapshot()
    let options = DisplayOptions()
    let collapsed = options.items(s.rows) { _ in false }
    XCTAssertEqual(collapsed.count, 1)
    let group = try XCTUnwrap(collapsed.first)
    XCTAssertNil(group.listener)
    XCTAssertEqual(group.id, "app:editor")
    XCTAssertEqual(group.owner, "Visual Studio Code")
    XCTAssertEqual(group.summary, "9 ports · 6 processes")
    XCTAssertEqual(group.memory, "192 MiB")
    XCTAssertEqual(group.protected, 6)
    XCTAssertEqual(group.groupSource, "PIDs 10000, 10001, 10002, 10003, 10004, 10005")
    let expanded = options.items(s.rows) { _ in true }
    XCTAssertEqual(expanded.compactMap(\.listener).map(\.id), s.rows.map(\.id))
    XCTAssertTrue(expanded.dropFirst().allSatisfy { $0.parent == group.id && $0.protected == 1 })
    let match = Filter.protected.matching(s.rows, query: "4105")
    XCTAssertEqual(options.items(match) { _ in false }.first?.listener?.port, 4105)
    s.targets[0].applicationID = "another-installation"
    XCTAssertEqual(options.items(s.rows) { _ in false }.count, 2)
    s.targets[0].applicationID = nil
    XCTAssertEqual(s.rows[0].groupID, "repo:/dev/site")
  }

  func testStopSweepGrowsAndShrinksAcrossTheTrack() {
    let track = CGRect(x: 0, y: 0, width: 300, height: 4)
    func segment(_ phase: Double) -> CGRect {
      StopSweep(phase: phase).path(in: track).boundingRect
    }
    let start = segment(0.2), middle = segment(0.5), end = segment(0.8)
    XCTAssertEqual(start.minX, track.minX, accuracy: 0.01)
    XCTAssertEqual(end.maxX, track.maxX, accuracy: 0.01)
    XCTAssertLessThan(start.width, middle.width)
    XCTAssertLessThan(end.width, middle.width)
    XCTAssertLessThan(middle.width, track.width)
    XCTAssertEqual(segment(1.2).width, start.width, accuracy: 0.01)
  }

  @MainActor func testStopProgressEndsWithItsListener() throws {
    var s = try Snapshot.example()
    let target = s.rows[1].target
    let data = Data("""
      {"target":"\(target.id)","owner":"Snowshift","scope":":5173",
       "startedAt":"2026-12-31T23:00:00.000Z","checkAt":"2026-12-31T23:00:05.000Z"}
      """.utf8)
    let stop = try Snapshot.decoder().decode(StopProgress.self, from: data)
    let store = Store(preview: s)
    XCTAssertFalse(store.isStopping(target.id))
    s.stopping = [stop]
    store.snapshot = s
    XCTAssertTrue(store.isStopping(target.id))
    XCTAssertEqual(store.activeStops.count, 1)
    XCTAssertFalse(store.isStopping("replacement"))
    store.connected = false
    XCTAssertFalse(store.isStopping(target.id))
    store.connected = true
    s.targets.removeAll { $0.id == target.id }
    store.snapshot = s
    XCTAssertFalse(store.isStopping(target.id))
    XCTAssertTrue(store.activeStops.isEmpty)
  }

  private func exampleProjects(_ s: Snapshot) -> [Project] {
    s.targets.compactMap { target in
      guard let path = target.projectRoot, let branch = target.branch else { return nil }
      let changed = target.owner == "Snowshift"
      return Project(name: target.owner, path: path, branch: branch, pinned: changed,
        git: GitStatus(upstream: "origin/" + branch, ahead: changed ? 2 : 0, behind: 0,
          changed: changed ? 3 : 0, staged: 0, modified: changed ? 2 : 0,
          untracked: changed ? 1 : 0, conflicts: 0, error: nil,
          latest: GitCommit(hash: "a82f31c", subject: changed ? "Improve project discovery" : "Update build settings",
            author: "Casey Lee", timestamp: s.capturedAt.timeIntervalSince1970 - (changed ? 7200 : 86400)),
          remote: GitRemote(name: "origin", destination: "https://github.com/demo/repo.git",
            web: "https://github.com/demo/repo", canFetch: true),
          lastEdit: changed ? s.capturedAt.timeIntervalSince1970 - 720 : nil), ports: target.ports,
        processes: 1, rssBytes: target.rssBytes)
    }
  }

  private func discoveredProject() throws -> Project {
    let data = Data("""
      {"name":"library","path":"/Users/demo/repos/team/library","pinned":false,
       "discovered":true,"branch":"develop","ports":[],"processes":0,"rssBytes":null,
       "git":{"pending":true,"upstream":"","ahead":0,"behind":0,"changed":0,
              "modified":0,"staged":0,"untracked":0,"conflicts":0}}
      """.utf8)
    return try JSONDecoder().decode(Project.self, from: data)
  }

  func testProjectViewOptions() throws {
    func project(_ path: String, _ branch: String, _ ports: [Int], _ rss: UInt64?, pin: Bool = false) -> Project {
      Project(name: (path as NSString).lastPathComponent, path: path, branch: branch,
        pinned: pin, git: nil, ports: ports, processes: ports.isEmpty ? 0 : 1,
        rssBytes: rss, discovered: true)
    }
    let a = project("/a/team/web", "main", [3040, 9020], 40)
    let b = project("/b/team/web", "", [5173], 80)
    let c = project("/a/team/api", "dev", [], nil, pin: true)
    let projects = [b, c, a]
    let initial = ProjectDisplay().sections(projects)
    XCTAssertEqual(initial.map(\.id), ["/a/team", "/b/team"])
    XCTAssertEqual(initial.first?.items.map(\.path), [c.path, a.path])
    func sorted(_ column: ProjectSort, _ ascending: Bool = true) -> [String] {
      ProjectDisplay(column: column, ascending: ascending, grouping: .none).sections(projects).flatMap(\.items).map(\.path)
    }
    XCTAssertEqual(sorted(.runningFirst), [c.path, a.path, b.path])
    let idle = project("/a/team/docs", "main", [], nil)
    XCTAssertTrue(ProjectSort.runningFirst.precedes(a, idle, ascending: true))
    XCTAssertTrue(ProjectSort.runningFirst.precedes(idle, a, ascending: false))
    XCTAssertEqual(sorted(.name, false), [c.path, b.path, a.path])
    XCTAssertEqual(sorted(.folder), [c.path, a.path, b.path])
    XCTAssertEqual(sorted(.branch, false), [c.path, a.path, b.path])
    XCTAssertEqual(sorted(.memory), [c.path, a.path, b.path])
    XCTAssertEqual(sorted(.memory, false), [c.path, b.path, a.path])
    XCTAssertEqual(sorted(.ports, false), [c.path, a.path, b.path])
    let groups = ProjectDisplay(column: .folder, ascending: false, grouping: .folder).sections(projects)
    XCTAssertEqual(groups.map(\.id), ["/a/team", "/b/team"])
    XCTAssertEqual(groups.map(\.running), [1, 1])
    XCTAssertEqual(groups.first?.items.map(\.path), [c.path, a.path])
    let byMemory = ProjectDisplay(column: .memory, ascending: false, grouping: .folder)
    XCTAssertEqual(byMemory.sections(projects).map(\.id), ["/a/team", "/b/team"])
    XCTAssertEqual(ProjectDisplay(grouping: .activity).sections(projects).map(\.title), ["Idle", "Running"])
    let mixed = [project("/kit10/api", "", [3000], nil), project("/kit2/web", "", [5173, 5174], nil),
      project("/kit2/worker", "", [], nil)]
    var view = ProjectDisplay(column: .name, ascending: true, grouping: .folder)
    XCTAssertEqual(view.sections(mixed).map(\.id), ["/kit2", "/kit10"])
    XCTAssertEqual(view.sections(mixed).first?.items.map(\.name), ["web", "worker"])
    view.column = .ports
    XCTAssertEqual(view.sections(mixed).map(\.id), ["/kit2", "/kit10"])
    XCTAssertEqual(view.sections(mixed).first?.items.map(\.name), ["worker", "web"])
    view.ascending = false
    XCTAssertEqual(view.sections(mixed).map(\.id), ["/kit10", "/kit2"])
    XCTAssertEqual(view.sections(mixed).last?.items.map(\.name), ["web", "worker"])
    XCTAssertEqual(ProjectDisplay(grouping: .branch).sections(projects).map(\.title), ["dev", "main", "No branch"])
  }

  @MainActor func testGitDetailCacheAndActivity() throws {
    let s = try Snapshot.example()
    let store = Store(preview: s)
    let projects = try exampleProjects(s) + [discoveredProject()]
    let ordered = ProjectDisplay(column: .activity, ascending: false, grouping: .none).sections(projects)[0].items
    XCTAssertTrue(ordered.first?.pinned == true)
    XCTAssertNil(ordered.last?.git?.latest)
    let p = ordered[0]
    XCTAssertEqual(p.git?.latest?.age(s.capturedAt), "2h ago")
    XCTAssertTrue(store.gitDetails.isEmpty)
    store.loadGitDetails(p)
    guard case .ready(let details) = store.gitDetails[p.path] else { return XCTFail("Missing details") }
    XCTAssertEqual(details.files.count, 3)
    XCTAssertEqual(details.total?.added, 70)
    XCTAssertEqual(details.commits.first?.hash, "a82f31c")
    XCTAssertNil(GitChange(path: "../outside", code: "M", openable: true, lines: nil).file(in: "/tmp/project"))
    if let tool = ProcessInfo.processInfo.environment["LIGHTKEEPER_TEST_CLI"] {
      let root = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
      try FileManager.default.createDirectory(at: root, withIntermediateDirectories: true)
      defer { try? FileManager.default.removeItem(at: root) }
      _ = try WorkspaceClient.run(["init", "-q", root.path], helper: URL(fileURLWithPath: "/usr/bin/git"))
      try Data("hello".utf8).write(to: root.appendingPathComponent("a file.txt"))
      let data = try WorkspaceClient.run(["git", "details", root.path, "--json"], helper: URL(fileURLWithPath: tool))
      let decoded = try JSONDecoder().decode(GitDetails.self, from: data)
      XCTAssertEqual(decoded.files.first?.path, "a file.txt")
      XCTAssertNotNil(decoded.files.first?.file(in: root.path))
      XCTAssertTrue(decoded.commits.isEmpty)
    }
  }

  func testProjectHelperFollowsRenamedParentFolder() throws {
    let files = FileManager.default
    let root = files.temporaryDirectory.appendingPathComponent(UUID().uuidString)
    let original = root.appendingPathComponent("old checkout")
    let bundle = original.appendingPathComponent("Lightkeeper.app")
    let helpers = bundle.appendingPathComponent("Contents/Helpers")
    try files.createDirectory(at: helpers, withIntermediateDirectories: true)
    defer { try? files.removeItem(at: root) }
    let stub = helpers.appendingPathComponent("lightkeeper")
    try Data("#!/bin/sh\necho \"$@\"\n".utf8).write(to: stub)
    try files.setAttributes([.posixPermissions: 0o700], ofItemAtPath: stub.path)
    let helper = WorkspaceClient.BundledHelper(bundleURL: bundle)
    let previous = try helper.executable()

    try files.moveItem(at: original, to: root.appendingPathComponent("renamed checkout"))
    XCTAssertFalse(files.fileExists(atPath: previous.path))
    let moved = try helper.executable()
    let data = try WorkspaceClient.run(["git", "--json", "--workspace"], helper: moved)
    XCTAssertEqual(String(decoding: data, as: UTF8.self), "git --json --workspace\n")

    try files.removeItem(at: moved)
    XCTAssertThrowsError(try helper.executable()) { error in
      XCTAssertTrue(error.localizedDescription.contains("Reopen Lightkeeper"))
    }
  }

  func testAIToolFiles() throws {
    let json = #"[{"path":"/demo/.agents/skills/code-review/SKILL.md","tool":"Shared Skills","kind":"Skill","added":false,"available":true,"pinned":true},{"path":"/demo/.claude/CLAUDE.md","tool":"Claude Code","kind":"Instructions","added":false,"available":true},{"path":"/demo/.npmrc","tool":"npm","added":false,"available":true}]"#
    let files = try JSONDecoder().decode([DeveloperFile].self, from: Data(json.utf8))
    let ai = files.filter(FileFilter.ai.includes)
    XCTAssertEqual(ai.map(\.name), ["code-review", "CLAUDE.md"])
    XCTAssertEqual(files.filter(FileFilter.configs.includes).map(\.name), [".npmrc"])
    XCTAssertTrue(ai[0].matches("review"))
    XCTAssertTrue(ai[1].matches("instructions"))
    XCTAssertEqual(ai[0].folder, "/demo/.agents/skills")
    XCTAssertEqual(FileDisplay().sections(ai).map(\.id), ["Shared Skills", "Claude Code"])
    let template = FileTemplate(id: "shared-skill", tool: "Shared Skills", kind: "Skill",
      path: ai[0].folder, suffix: "/SKILL.md")
    XCTAssertTrue(template.accepts("code-review"))
    XCTAssertEqual(template.destination("code-review"), ai[0].path)
    for name in ["", "../escape", "two--parts", "A B", String(repeating: "a", count: 65)] {
      XCTAssertFalse(template.accepts(name))
    }
  }

  func testDeveloperFiles() throws {
    let json = #"[{"path":"/Users/demo/.npmrc","tool":"npm","added":false,"available":true},{"path":"/Users/demo/Developer/local.env","tool":"","added":true,"available":false}]"#
    let files = try JSONDecoder().decode([DeveloperFile].self, from: Data(json.utf8))
    XCTAssertEqual(files.first?.name, ".npmrc")
    XCTAssertTrue(files[0].matches("NPM"))
    XCTAssertFalse(files[0].matches("env"))
    XCTAssertTrue(files[1].matches("developer/LOCAL"))
    XCTAssertFalse(files[1].available)
    XCTAssertEqual(files[1].source, "Added")
  }

  @MainActor func testSizeMetadata() throws {
    let store = Store(preview: try Snapshot.example())
    XCTAssertTrue(store.projectSizes.isEmpty)
    store.measureFolder("/demo/repo")
    guard case .measured(let size) = store.projectSizes["/demo/repo"] else {
      return XCTFail("Expected demo size")
    }
    XCTAssertEqual(size.files, 3246)
    XCTAssertFalse(size.partial)
    XCTAssertNil(store.measuringProject)
    XCTAssertEqual(fileSizeLabel(0), "0 B")
    XCTAssertEqual(fileSizeLabel(273_000_000), "273 MB")
    XCTAssertTrue(FolderSize(bytes: 17, files: 1, partial: true).label.contains("1 file · partial"))
    let json = #"[{"path":"/a","tool":"Git","added":false,"available":true,"sizeBytes":2000},{"path":"/b","tool":"Git","added":false,"available":true,"sizeBytes":0},{"path":"/c","tool":"Git","added":true,"available":false}]"#
    var files = try JSONDecoder().decode([DeveloperFile].self, from: Data(json.utf8))
    var view = FileDisplay(column: .size)
    XCTAssertEqual(view.sections(files)[0].items.map(\.name), ["b", "a", "c"])
    view.ascending = false
    XCTAssertEqual(view.sections(files)[0].items.map(\.name), ["a", "b", "c"])
    files[1].pinned = true
    XCTAssertEqual(view.sections(files)[0].items.map(\.name), ["b", "a", "c"])
  }

  func testModifiedFileOrder() throws {
    let json = #"[{"path":"/a","tool":"Git","added":false,"available":true,"modifiedAt":200},{"path":"/b","tool":"Git","added":false,"available":true,"modifiedAt":95},{"path":"/c","tool":"","added":true,"available":false}]"#
    var files = try JSONDecoder().decode([DeveloperFile].self, from: Data(json.utf8))
    var view = FileDisplay(column: .modified, grouping: .none)
    XCTAssertEqual(view.sections(files)[0].items.map(\.name), ["b", "a", "c"])
    view.ascending = false
    XCTAssertEqual(view.sections(files)[0].items.map(\.name), ["a", "b", "c"])
    files[1].pinned = true
    XCTAssertEqual(view.sections(files)[0].items.map(\.name), ["b", "a", "c"])
    XCTAssertEqual(files[0].modifiedDate?.age(at: Date(timeIntervalSince1970: 920)), "12m ago")
  }

  func testFileViewOptions() {
    let z = DeveloperFile(path: "/work/z/config", tool: "", added: true, available: false)
    let a = DeveloperFile(path: "/work/a/config", tool: "Git", added: false, available: true)
    let b = DeveloperFile(path: "/work/a/other", tool: "Git", added: false, available: true)
    let items = [z, b, a]
    var display = FileDisplay()
    XCTAssertEqual(FileSort.allCases, [.name, .folder, .tool, .source, .modified, .size])
    XCTAssertEqual(display.column, .name)
    XCTAssertTrue(display.ascending)
    XCTAssertEqual(display.grouping, .tool)
    XCTAssertEqual(display.sections(items).map(\.id), ["Added", "Git"])
    XCTAssertEqual(display.sections(items).last?.items.map(\.id), [a.path, b.path])
    display.grouping = .none
    XCTAssertEqual(display.sections(items).first?.items.map(\.id), [a.path, z.path, b.path])
    for column in FileSort.allCases {
      display.column = column
      display.ascending = true
      let ids = display.sections(items).flatMap(\.items).map(\.id)
      XCTAssertEqual(Set(ids), Set(items.map(\.id)))
      if column == .name || column == .folder { XCTAssertEqual(ids.first, a.path) }
      display.ascending = false
      XCTAssertEqual(display.sections(items).flatMap(\.items).map(\.id), Array(ids.reversed()))
    }
    display = FileDisplay(column: .folder, ascending: false, grouping: .folder)
    XCTAssertEqual(display.sections(items).map(\.id), ["/work/z", "/work/a"])
    display = FileDisplay(column: .name, grouping: .source)
    let sections = display.sections(items)
    XCTAssertEqual(sections.map(\.id), ["Added", "Detected"])
    XCTAssertEqual(sections.last?.items.map(\.id), [a.path, b.path])
    display.grouping = .tool
    XCTAssertEqual(display.sections(items).map(\.id), ["Added", "Git"])
    XCTAssertEqual(display.sections(items.filter { $0.matches("other") }).flatMap(\.items).map(\.id), [b.path])
    XCTAssertTrue(display.sections([]).isEmpty)
  }

  func testFileSortingOrdersGroupsAndRows() {
    let items = [
      DeveloperFile(path: "/a/zeta", tool: "Git", added: false, available: true),
      DeveloperFile(path: "/b/middle", tool: "npm", added: false, available: true),
      DeveloperFile(path: "/c/alpha", tool: "SSH", added: false, available: true),
      DeveloperFile(path: "/a/beta", tool: "Git", added: false, available: true),
    ]
    var display = FileDisplay(column: .name, grouping: .tool)
    let byName = display.sections(items)
    XCTAssertEqual(byName.map(\.id), ["Git", "npm", "SSH"])
    XCTAssertEqual(byName.flatMap(\.items).map(\.name), ["beta", "zeta", "middle", "alpha"])
    display.ascending = false
    let reversed = display.sections(items)
    XCTAssertEqual(reversed.map(\.id), ["SSH", "npm", "Git"])
    XCTAssertEqual(reversed.last?.items.map(\.name), ["zeta", "beta"])

    display.column = .folder
    XCTAssertEqual(display.sections(items).map(\.id), ["SSH", "npm", "Git"])
    display.grouping = .folder
    display.column = .tool
    XCTAssertEqual(display.sections(items).map(\.id), ["/c", "/b", "/a"])
    display.column = .source
    let added = DeveloperFile(path: "/z/notes", tool: "", added: true, available: true)
    XCTAssertEqual(display.sections(items + [added]).map(\.id), ["/z", "/c", "/b", "/a"])
    display.ascending = true
    XCTAssertEqual(display.sections(items + [added]).map(\.id), ["/a", "/b", "/c", "/z"])
  }

  @MainActor func testSortChoicesFollowGrouping() throws {
    let store = Store(preview: try Snapshot.example())
    for group in FileGrouping.allCases {
      let excluded: FileSort? = [.tool: .tool, .source: .source, .folder: .folder][group]
      store.fileDisplay.grouping = group
      XCTAssertEqual(store.fileDisplay.sortOptions, FileSort.allCases.filter { $0 != excluded })
    }
    for group in ProjectGrouping.allCases {
      let excluded: ProjectSort? = [.activity: .runningFirst, .branch: .branch, .folder: .folder][group]
      store.projectDisplay.grouping = group
      XCTAssertEqual(store.projectDisplay.sortOptions, ProjectSort.allCases.filter { $0 != excluded })
    }
    store.fileDisplay = FileDisplay(column: .folder, ascending: false, grouping: .folder)
    XCTAssertEqual(store.fileDisplay.activeColumn, .name)
    XCTAssertEqual(ViewScope.files(.all, "").summary(store).sort, "Name")
    store.fileDisplay.grouping = .tool
    XCTAssertEqual(store.fileDisplay.activeColumn, .folder)
    XCTAssertFalse(store.fileDisplay.ascending)
    store.fileDisplay.grouping = .folder
    store.fileDisplay.activeColumn = .source
    store.fileDisplay.grouping = .none
    XCTAssertEqual(store.fileDisplay.activeColumn, .source)

    store.projectDisplay = ProjectDisplay(column: .runningFirst, ascending: true, grouping: .activity)
    XCTAssertEqual(store.projectDisplay.activeColumn, .name)
    XCTAssertEqual(ViewScope.projects(.all, "").summary(store).sort, "Name")
    XCTAssertTrue(store.projectDisplay.sortOptions.contains(.activity))
    store.projectDisplay.grouping = .branch
    XCTAssertEqual(store.projectDisplay.activeColumn, .runningFirst)
    XCTAssertEqual(ViewScope.projects(.all, "").summary(store).sort, "Running first")
    store.projectDisplay.ascending = false
    XCTAssertEqual(ViewScope.projects(.all, "").summary(store).sort, "Idle first")
    store.projectDisplay.activeColumn = .changes
    store.projectDisplay.grouping = .gitStatus
    XCTAssertEqual(store.projectDisplay.activeColumn, .changes)
  }

  func testFolderAndFileOrder() {
    let files = [
      DeveloperFile(path: "/kit10/a", tool: "Git", added: false, available: true),
      DeveloperFile(path: "/kit2/z10", tool: "AWS", added: false, available: true),
      DeveloperFile(path: "/kit2/z2", tool: "Zsh", added: false, available: true),
      DeveloperFile(path: "/kit3/b", tool: "npm", added: false, available: true, pinned: true),
    ]
    var view = FileDisplay(grouping: .folder)
    let initial = view.sections(files)
    XCTAssertEqual(initial.map(\.id), ["/kit3", "/kit2", "/kit10"])
    XCTAssertEqual(initial[1].items.map(\.name), ["z2", "z10"])
    view.column = .tool
    XCTAssertEqual(view.sections(files).map(\.id), initial.map(\.id))
    XCTAssertEqual(view.sections(files)[1].items.map(\.name), ["z10", "z2"])
    view.ascending = false
    XCTAssertEqual(view.sections(files).map(\.id), ["/kit3", "/kit10", "/kit2"])
    XCTAssertEqual(view.sections(files).last?.items.map(\.name), ["z2", "z10"])
    XCTAssertEqual(view.sections(files.filter { $0.tool != "Zsh" }).map(\.id), ["/kit3", "/kit10", "/kit2"])
  }

  @MainActor func testPinsKeepSeparateIdentitiesAndRespectFilters() throws {
    let snapshot = try multiPortSnapshot()
    let store = Store(preview: snapshot)
    store.projects = try exampleProjects(Snapshot.example())
    let row = try XCTUnwrap(store.rows.first { $0.port == 4101 })
    store.togglePin(row)
    let pin = try JSONDecoder().decode(PortPin.self, from:
      JSONSerialization.data(withJSONObject: ["project": try XCTUnwrap(row.target.projectRoot), "port": 4101]))
    XCTAssertEqual(store.portPins, [pin])
    XCTAssertEqual(Filter.pinned.matching(store.rows, query: "").map(\.port), [4101])
    XCTAssertTrue(Filter.pinned.matching(store.rows, query: "4100").isEmpty)
    let grouped = store.display.items(store.rows) { _ in true }
    XCTAssertEqual(grouped.first?.id, row.groupID)
    XCTAssertEqual(grouped.dropFirst().first?.listener?.port, 4101)
    for column in Column.allCases {
      for ascending in [true, false] {
        let flat = DisplayOptions(grouped: false, column: column, ascending: ascending)
        XCTAssertEqual(flat.items(store.rows) { _ in true }.first?.listener?.port, 4101)
        let groups = DisplayOptions(column: column, ascending: ascending)
        XCTAssertEqual(groups.items(store.rows) { _ in false }.first?.id, row.groupID)
        XCTAssertEqual(groups.items(store.rows) { _ in true }.dropFirst().first?.listener?.port, 4101)
      }
    }
    let project = try XCTUnwrap(store.projects.first { $0.pinned })
    store.togglePin(project)
    XCTAssertFalse(store.projects.contains(where: \.pinned))
    XCTAssertEqual(store.portPins, [pin])
    let protected = try XCTUnwrap(snapshot.rows.first { $0.target.protectedReason != nil })
    store.togglePin(protected)
    XCTAssertEqual(Filter.pinned.matching(store.rows, query: "").count, 1)
    store.display.showProtected = true
    XCTAssertEqual(Filter.pinned.matching(store.rows, query: "").count, 2)
    store.togglePin(row)
    XCTAssertTrue(Filter.pinned.matching(store.rows, query: "").allSatisfy { $0.target.protectedReason != nil })
  }

  func testPinnedFileOrderAndSource() {
    let a = DeveloperFile(path: "/a", tool: "Git", added: false, available: true)
    let b = DeveloperFile(path: "/b", tool: "Git", added: false, available: true, pinned: true)
    let files = [a, b]
    XCTAssertEqual(FileDisplay().sections(files).first?.items.map(\.path), ["/b", "/a"])
    XCTAssertEqual(FileDisplay(column: .name).sections(files).first?.items.map(\.path), ["/b", "/a"])
    XCTAssertEqual(files.filter(FileFilter.pinned.includes).map(\.path), ["/b"])
    XCTAssertTrue(FileFilter.detected.includes(b))
    XCTAssertFalse(FileFilter.added.includes(b))
  }

  func testFilePinsLeadGroupsAndSortWithinEachSet() {
    func file(_ name: String, _ tool: String, pinned: Bool = false) -> DeveloperFile {
      DeveloperFile(path: "/\(tool)/\(name)", tool: tool, added: false, available: true, pinned: pinned)
    }
    let files = [file("a", "Git"), file("z", "Git", pinned: true), file("b", "Git"),
      file("y", "Git", pinned: true), file("0", "AWS"), file("zz", "Zsh")]
    for column in FileSort.allCases {
      for ascending in [true, false] {
        var view = FileDisplay(column: column, ascending: ascending)
        let groups = view.sections(files)
        XCTAssertEqual(groups.first?.id, "Git")
        XCTAssertEqual(groups.first?.items.map(\.isPinned), [true, true, false, false])
        if column == .name {
          XCTAssertEqual(groups.first?.items.map(\.name),
            ascending ? ["y", "z", "a", "b"] : ["z", "y", "b", "a"])
        }
        view.grouping = .none
        XCTAssertEqual(view.sections(files).first?.items.map(\.isPinned), [true, true, false, false, false, false])
      }
    }
  }

  func testOnlyVisiblePinsPromoteGroups() {
    func file(_ name: String, _ tool: String, pinned: Bool = false) -> DeveloperFile {
      DeveloperFile(path: "/\(tool)/\(name)", tool: tool, added: false, available: true, pinned: pinned)
    }
    let files = [file("a", "A"), file("b", "B"), file("m", "B", pinned: true),
      file("n", "C", pinned: true), file("z", "D")]
    var view = FileDisplay(column: .name)
    XCTAssertEqual(view.sections(files).map(\.id), ["B", "C", "A", "D"])
    view.ascending = false
    XCTAssertEqual(view.sections(files).map(\.id), ["C", "B", "D", "A"])
    XCTAssertEqual(view.sections(files.filter { $0.name != "m" }).map(\.id), ["C", "D", "B", "A"])
  }

  func testEachTabRetainsItsOwnSearchAndFilter() {
    var navigation = WorkspaceNavigation()
    for section in SectionMode.allCases {
      navigation[keyPath: WorkspaceNavigation.search(section)] = section.rawValue
    }
    navigation.portFilter = .timed
    navigation.fileFilter = .added
    navigation.projectFilter = .running
    XCTAssertEqual(navigation.projectQuery, "Projects")
    XCTAssertEqual(navigation.portQuery, "Ports")
    XCTAssertEqual(navigation.fileQuery, "Files")
    XCTAssertEqual(navigation.projectFilter, .running)
    XCTAssertEqual(navigation.portFilter, .timed)
    XCTAssertEqual(navigation.fileFilter, .added)
    XCTAssertEqual(WorkspaceNavigation().projectQuery, "")
  }

  @MainActor func testBothViewsFollowSharedNavigation() throws {
    _ = NSApplication.shared
    let store = Store(preview: try Snapshot.example())
    // Recreating either scene must immediately restore the shared controls.
    func menuHeight() -> CGFloat {
      NSHostingView(rootView: MenuPanel().environmentObject(store)).fittingSize.height
    }
    func desktopHeight() -> CGFloat {
      NSHostingView(rootView: Desktop().environmentObject(store).frame(width: 940)).fittingSize.height
    }
    for section in SectionMode.allCases {
      store.navigation.section = section
      let closedMenu = menuHeight()
      let closedDesktop = desktopHeight()
      store.navigation.showingView = true
      XCTAssertEqual(menuHeight() - closedMenu, Panel.target, accuracy: 1, section.rawValue)
      XCTAssertGreaterThan(desktopHeight(), closedDesktop, section.rawValue)
      store.navigation.showingView = false
    }

    store.files.items = [
      DeveloperFile(path: "/demo/.npmrc", tool: "npm", added: false, available: true),
      DeveloperFile(path: "/demo/.codex/config.toml", tool: "Codex", added: false, available: true, kind: "Settings"),
    ]
    store.navigation.section = .files
    let all = menuHeight()
    store.navigation.fileFilter = .ai
    XCTAssertLessThan(menuHeight(), all)
    store.navigation.fileQuery = "codex"
    store.navigation.section = .ports
    store.navigation.portFilter = .timed
    store.navigation.section = .files
    XCTAssertEqual(store.navigation.fileFilter, .ai)
    XCTAssertEqual(store.navigation.fileQuery, "codex")
    XCTAssertEqual(store.navigation.portFilter, .timed)
  }

  @MainActor func testSharedViewIndicatorsAndVisibility() throws {
    let store = Store(preview: try Snapshot.example())
    func summary(_ tab: SectionMode) -> ViewSummary { store.navigation.scope(for: tab).summary(store) }
    for (tab, group) in [(SectionMode.projects, "Folder"), (.ports, "Project"), (.files, "Tool")] {
      XCTAssertEqual(summary(tab).group, group)
      XCTAssertFalse(summary(tab).filtered)
    }
    store.navigation.projectFilter = .changed
    store.navigation.fileQuery = "code-review"
    store.navigation.portQuery = "  "
    XCTAssertTrue(summary(.projects).details.contains("Changed"))
    XCTAssertTrue(summary(.files).filtered)
    XCTAssertFalse(summary(.files).details.contains("code-review"))
    XCTAssertFalse(summary(.ports).filtered)
    store.projectDisplay.grouping = .gitStatus
    store.display.grouped = false
    store.fileDisplay.ascending = false
    XCTAssertEqual(summary(.projects).group, "Git status")
    XCTAssertNil(summary(.ports).group)
    XCTAssertTrue(summary(.files).details.contains("descending"))
    store.navigation.projectFilter = .all
    store.showHiddenProjects = true
    XCTAssertTrue(summary(.projects).filtered)
    store.toggleProtectedPorts()
    XCTAssertTrue(summary(.ports).filtered)
    store.navigation.portFilter = .protected
    store.toggleProtectedPorts()
    XCTAssertEqual(store.navigation.portFilter, .all)
    XCTAssertFalse(summary(.ports).filtered)
    store.navigation.portFilter = .pinned
    store.toggleProtectedPorts()
    XCTAssertEqual(store.navigation.portFilter, .pinned)
  }

  @MainActor func testProjectPortLinkKeepsCompatibleFilters() throws {
    let store = Store(preview: try multiPortSnapshot())
    let row = try XCTUnwrap(store.rows.first { Filter.timed.allows($0) })
    store.navigation = WorkspaceNavigation(showingView: true, portQuery: " \(row.port) ",
      projectQuery: "test", portFilter: .timed, projectFilter: .running)
    store.groupExpansion[.ports, row.groupID] = false
    store.revealPort(row)
    XCTAssertEqual(store.navigation.section, .ports)
    XCTAssertTrue(store.groupExpansion[.ports, row.groupID])
    XCTAssertEqual(store.navigation.portFilter, .timed)
    XCTAssertEqual(store.navigation.portQuery, " \(row.port) ")
    store.navigation.section = .projects
    store.navigation.portQuery = "does-not-match"
    store.navigation.portFilter = .none
    store.revealPort(row)
    XCTAssertEqual(store.navigation.portFilter, .all)
    XCTAssertEqual(store.navigation.portQuery, "")
    XCTAssertEqual(store.navigation.projectQuery, "test")
    XCTAssertEqual(store.navigation.projectFilter, .running)
    XCTAssertTrue(store.navigation.showingView)
  }

  @MainActor func testProjectsOpenByDefault() throws {
    let store = Store(preview: try Snapshot.example())
    XCTAssertEqual(store.navigation.section, .projects)
    XCTAssertEqual(store.projectDisplay.grouping, .folder)
    XCTAssertEqual(store.projectDisplay.activeColumn, .changes)
    XCTAssertFalse(store.projectDisplay.ascending)
  }

  @MainActor func testProjectGitViews() throws {
    XCTAssertEqual(SectionMode.allCases, [.projects, .ports, .files])
    let s = try Snapshot.example()
    let store = Store(preview: s)
    let pending = try discoveredProject()
    var idle = pending
    idle.git = GitStatus(upstream: "", ahead: 0, behind: 0, changed: 12, staged: 1,
      modified: 9, untracked: 2, conflicts: 0, error: nil)
    var projects = exampleProjects(s)
    let pinned = try XCTUnwrap(projects.first { $0.pinned })
    projects.append(idle)
    store.projects = projects
    let changed = store.projectList().matches.filter(ProjectFilter.changed.allows)
    XCTAssertEqual(Set(changed.map(\.path)), [idle.path, pinned.path])
    XCTAssertFalse(ProjectFilter.running.allows(idle))
    store.toggleHidden(idle)
    XCTAssertEqual(store.projectList().matches.filter(ProjectFilter.changed.allows).map(\.path), [pinned.path])
    store.showHiddenProjects = true
    XCTAssertEqual(store.projectList().matches.filter(ProjectFilter.changed.allows).count, 2)
    var failed = pending
    failed.git = .refreshNeeded
    var local = pending
    local.git = nil
    var conflicted = pending
    conflicted.git = GitStatus(upstream: "origin/main", ahead: 2, behind: 0, changed: 1, staged: 0,
      modified: 0, untracked: 0, conflicts: 1, error: nil)
    let rows = projects + [pending, failed, local, conflicted]
    let groups = ProjectDisplay(ascending: true, grouping: .gitStatus).sections(rows)
    XCTAssertEqual(groups.map(\.title), ["Changed", "Conflicts", "Clean", "Not checked", "Unavailable", "Local folders"])
    XCTAssertTrue(ProjectFilter.changed.allows(conflicted))
    for ascending in [true, false] {
      let sorted = ProjectDisplay(column: .changes, ascending: ascending, grouping: .none).sections(rows)[0].items
      XCTAssertEqual(sorted.prefix(6).compactMap { $0.git?.changeCount },
        ascending ? [3, 0, 0, 0, 1, 12] : [3, 12, 1, 0, 0, 0])
      XCTAssertTrue(sorted.suffix(3).allSatisfy { $0.git?.changeCount == nil && !ProjectFilter.changed.allows($0) })
    }
  }

  @MainActor func testHiddenFolderIncludesLiveAndPinnedProjects() throws {
    let s = try Snapshot.example()
    let store = Store(preview: s)
    let idle = try discoveredProject()
    store.projects = exampleProjects(s) + [idle]
    let pinned = try XCTUnwrap(store.projects.first { $0.pinned })
    let folder = pinned.folder
    let ports = store.rows.map(\.id)
    store.toggleHidden(pinned)
    store.setFolderHidden(folder, hidden: true)
    XCTAssertNil(store.hiddenFolder(containing: folder + "-old/other"))
    XCTAssertEqual(store.hiddenFolder(containing: folder + "/team/web"), folder)
    XCTAssertEqual(store.projectList().hiddenCount, 4)
    XCTAssertEqual(store.projectList().matches.map(\.path), [idle.path])
    store.projects = [idle]
    XCTAssertEqual(store.projectList().hiddenCount, 4)
    store.showHiddenProjects = true
    XCTAssertEqual(store.projectList().matches.count, 5)
    store.projects = exampleProjects(s) + [idle]
    store.setFolderHidden(folder, hidden: false)
    store.showHiddenProjects = false
    XCTAssertEqual(store.projectList().hiddenCount, 1)
    XCTAssertTrue(store.hiddenProjects.contains(pinned.path))
    XCTAssertTrue(store.projects.first { $0.path == pinned.path }?.pinned == true)
    XCTAssertEqual(store.rows.map(\.id), ports)
  }

  @MainActor func testHiddenProjectAcrossViewsAndLiveUpdates() throws {
    let s = try Snapshot.example()
    let store = Store(preview: s)
    store.projects = exampleProjects(s)
    let p = try XCTUnwrap(store.projects.first { $0.pinned })
    let ports = store.rows.map(\.id)
    store.toggleHidden(p)
    XCTAssertEqual(store.projectList().hiddenCount, 1)
    XCTAssertTrue(store.projectList(query: "5173").matches.isEmpty)
    XCTAssertTrue(store.projectList().matches.filter(ProjectFilter.pinned.allows).isEmpty)
    store.projects = []
    XCTAssertFalse(store.projectList().matches.contains { $0.path == p.path })
    store.projects = exampleProjects(s)
    store.showHiddenProjects = true
    XCTAssertEqual(store.projectList(query: "5173").matches.first?.path, p.path)
    store.toggleHidden(p)
    XCTAssertFalse(store.showHiddenProjects)
    XCTAssertEqual(store.projectList().hiddenCount, 0)
    XCTAssertEqual(store.projectList().matches.first { $0.pinned }?.path, p.path)
    XCTAssertEqual(store.rows.map(\.id), ports)
  }

  @MainActor func testIdleProjectsAndFilters() throws {
    let s = try Snapshot.example()
    let store = Store(preview: s)
    store.projects = try exampleProjects(s) + [discoveredProject()]
    let all = store.projectList().matches
    XCTAssertEqual(all.count, 5)
    XCTAssertEqual(all.filter(ProjectFilter.running.allows).count, 4)
    XCTAssertEqual(all.filter(ProjectFilter.pinned.allows).count, 1)
    let idle = try XCTUnwrap(all.first { $0.matches("team/library") })
    XCTAssertEqual(idle.portCount, "Idle")
    XCTAssertEqual(idle.git?.summary, "Not checked")
    XCTAssertEqual(idle.discovered, true)
    store.snapshot?.targets.removeAll()
    XCTAssertEqual(store.projectList().matches.count, 2)
  }

  @MainActor func testLiveProjectSummary() throws {
    let s = try multiPortSnapshot()
    let store = Store(preview: s)
    let pending = try XCTUnwrap(store.projectList().matches.first { $0.ports.contains(5173) })
    XCTAssertEqual(pending.git?.error, "Refresh Git")
    store.projects = exampleProjects(try Snapshot.example())
    let item = try XCTUnwrap(store.projectList().matches.first { $0.ports.contains(5173) })
    XCTAssertEqual(item.ports, [4100, 4101, 5173])
    XCTAssertEqual(item.memory, "438 MiB")
    XCTAssertEqual(item.processes, 2)
    store.snapshot?.targets.removeAll()
    XCTAssertEqual(store.projectList().matches.count, 1)
    XCTAssertEqual(store.projectList().matches.first?.portCount, "Idle")
  }

  func testWorkspace() throws {
    let snapshot = try Snapshot.example()
    let p = try XCTUnwrap(exampleProjects(snapshot).first { $0.pinned })
    XCTAssertTrue(p.matches("5173"))
    XCTAssertTrue(p.matches("HOLLOW"))
    XCTAssertTrue(p.includes(snapshot.rows[1]))
    XCTAssertEqual(p.git?.summary, "3 changes")
    XCTAssertEqual(p.memory, "342 MiB")
    if let tool = ProcessInfo.processInfo.environment["LIGHTKEEPER_TEST_CLI"] {
      let data = try WorkspaceClient.run(["--demo=stack", "projects", "--json"],
        helper: URL(fileURLWithPath: tool))
      let projects = try JSONDecoder().decode([Project].self, from: data)
      let snow = try XCTUnwrap(projects.first { $0.ports.contains(5173) })
      XCTAssertEqual(snow.ports.count, 10)
      XCTAssertEqual(snow.memory, "582 MiB")
      XCTAssertEqual(snow.git?.ahead, 2)
      let payload = try WorkspaceClient.run(["--demo=stack", "git", "--json", "--workspace"],
        helper: URL(fileURLWithPath: tool))
      let workspace = try JSONDecoder().decode(WorkspaceSnapshot.self, from: payload)
      XCTAssertEqual(workspace.projects.map(\.path), projects.map(\.path))
      XCTAssertTrue(workspace.hidden.isEmpty)
      XCTAssertTrue(workspace.hiddenFolders.isEmpty)
      XCTAssertTrue(workspace.folders.isEmpty)
      XCTAssertTrue(workspace.exclusions.isEmpty)
    }
  }

  func testBindingsAndQuickActions() throws {
    for address in ["127.0.0.1", "127.0.0.2", "::1", "::ffff:127.0.0.1"] {
      XCTAssertFalse(Endpoint(address: address, port: 80).networkBound, address)
    }
    for address in ["0.0.0.0", "::", "192.168.1.4", "fe80::1%en0", "::ffff:192.168.1.4"] {
      XCTAssertTrue(Endpoint(address: address, port: 80).networkBound, address)
    }
    let data = Data("""
      {"id":"fixture","revision":1,"pid":123,"owner":"server","web":true,
       "schedule":{"mode":"none"},"endpoints":[
        {"address":"127.0.0.1","port":4100},{"address":"::","port":4100},
        {"address":"::1","port":4101},{"address":"192.168.1.4","port":4102},
        {"address":"::","port":4103},{"address":"0.0.0.0","port":4104}]}
      """.utf8)
    let target = try Snapshot.decoder().decode(Target.self, from: data)
    func row(_ port: Int) -> Listener { Listener(target: target, port: port) }
    XCTAssertTrue(row(4100).networkBound)
    XCTAssertFalse(row(4101).networkBound)
    XCTAssertEqual(row(4100).copyAddress, "http://127.0.0.1:4100/")
    XCTAssertEqual(row(4101).copyAddress, "http://[::1]:4101/")
    XCTAssertNil(row(4102).url)
    XCTAssertEqual(row(4102).copyAddress, "192.168.1.4:4102")
    XCTAssertEqual(row(4103).url?.absoluteString, "http://[::1]:4103/")
    XCTAssertEqual(row(4104).url?.absoluteString, "http://127.0.0.1:4104/")
    XCTAssertNil(row(4105).copyAddress)
    let database = try XCTUnwrap(Snapshot.example().rows.first { $0.port == 5432 })
    XCTAssertNil(database.url)
    XCTAssertEqual(database.copyAddress, "127.0.0.1:5432")
  }

  @MainActor func testPortAddressLinksFitMenu() throws {
    _ = NSApplication.shared
    let snapshot = try Snapshot.example()
    let store = Store(preview: snapshot)
    let web = try XCTUnwrap(snapshot.rows.first { $0.url != nil })
    let database = try XCTUnwrap(snapshot.rows.first { $0.port == 5432 })
    func width<V: View>(_ view: V) -> CGFloat {
      NSHostingView(rootView: view.environmentObject(store)).fittingSize.width
    }
    let links = width(AddressLinks(row: web))
    let copyOnly = width(AddressLinks(row: database))
    XCTAssertGreaterThan(copyOnly, 0)
    XCTAssertGreaterThan(links, copyOnly)
    // Allow for the menu row insets and the gap after the PID.
    XCTAssertLessThanOrEqual(width(ProcessScope(target: web.target)) + links + 26 + 16, 394)
  }

  @MainActor func testSharedGroupExpansion() throws {
    let store = Store(preview: try multiPortSnapshot())
    XCTAssertEqual(store.display.grouping, .project)
    let project = GroupExpansion.Scope.projects(.folder)
    let file = GroupExpansion.Scope.files(.folder)
    let folder = "/work"
    func ports() -> [ListenerItem] {
      store.display.items(store.rows) { store.groupExpansion[.ports, $0] }
    }
    let group = try XCTUnwrap(ports().first { $0.listener == nil })
    XCTAssertEqual(ports().filter { $0.parent == group.id }.count, 3)
    store.groupExpansion.setAll(expanded: false)
    XCTAssertFalse(store.groupExpansion[project, folder])
    XCTAssertFalse(store.groupExpansion[file, folder])
    XCTAssertFalse(store.groupExpansion[.files(.tool), "new tool"])
    XCTAssertFalse(ports().contains { $0.parent == group.id })
    XCTAssertTrue(store.groupExpansion[.projects(.none), ""])
    XCTAssertTrue(store.groupExpansion[.files(.none), ""])

    store.groupExpansion[project, folder].toggle()
    store.navigation.section = .files
    XCTAssertFalse(store.groupExpansion[file, folder])
    store.navigation.section = .projects
    XCTAssertTrue(store.groupExpansion[project, folder])
    store.groupExpansion[.ports, group.id] = true
    XCTAssertEqual(ports().filter { $0.parent == group.id }.count, 3)

    store.groupExpansion.setAll(expanded: true)
    XCTAssertTrue(store.groupExpansion[file, folder])
    XCTAssertTrue(store.groupExpansion[project, folder])
    store.groupExpansion[.ports, group.id].toggle()
    XCTAssertFalse(ports().contains { $0.parent == group.id })
    store.groupExpansion.setAll(expanded: true)
    XCTAssertTrue(ports().contains { $0.parent == group.id })
  }

  func testDisplayOptions() throws {
    let s = try multiPortSnapshot()
    var options = DisplayOptions()
    XCTAssertEqual(options.grouping, .project)
    options.grouping = .none
    let flat = options.items(s.rows, isExpanded: { _ in false })
    XCTAssertEqual(flat.map(\.id), s.rows.map(\.id))
    options.fullProcess = true
    XCTAssertEqual(options.items(s.rows, isExpanded: { _ in false }).map(\.id), flat.map(\.id))
    XCTAssertEqual(options.grouping, .none)
    options.grouping = .project
    XCTAssertTrue(options.grouped)
    let collapsed = options.items(s.rows, isExpanded: { _ in false })
    let group = try XCTUnwrap(collapsed.first { $0.listener == nil })
    XCTAssertEqual(collapsed.count, 6)
    XCTAssertEqual(group.owner, "Snowshift")
    XCTAssertEqual(group.ports, [4100, 4101, 5173])
    XCTAssertEqual(group.processes, 2)
    XCTAssertEqual(group.memory, "438 MiB")
    XCTAssertEqual(group.timed, 1)
    XCTAssertEqual(group.next?.caption(s.capturedAt), "18m left")
    options.column = .rss
    options.ascending = false
    XCTAssertEqual(options.items(s.rows, isExpanded: { _ in false }).first?.id, group.id)
    options.column = .stop
    options.ascending = true
    let expanded = options.items(s.rows) { $0 == group.id }
    XCTAssertEqual(expanded.first?.id, group.id)
    XCTAssertEqual(
      expanded.filter { $0.parent == group.id }.compactMap { $0.listener?.port },
      [5173, 4100, 4101])
    let match = options.items(s.rows.filter { $0.matches("4101") }, isExpanded: { _ in false })
    XCTAssertEqual(match.first?.listener?.target.executable, "snowshift-background-worker-service")
    XCTAssertEqual(
      options.items(s.rows.filter { $0.matches("worker") }, isExpanded: { _ in false }).first?.processes, 1)
  }

  func testSortFieldAndDirectionAreIndependent() throws {
    let rows = try Snapshot.example().rows
    var display = DisplayOptions()
    display.selectHeader(.rss)
    XCTAssertTrue(display.ascending)
    XCTAssertEqual(display.items(rows, isExpanded: { _ in false }).first?.listener?.port, 7000)
    display.selectHeader(.rss)
    XCTAssertFalse(display.ascending)
    XCTAssertEqual(display.column, .rss)
    XCTAssertEqual(display.items(rows, isExpanded: { _ in false }).first?.listener?.port, 5174)
    display.selectHeader(.port)
    XCTAssertFalse(display.ascending)
    XCTAssertEqual(display.items(rows, isExpanded: { _ in false }).first?.listener?.port, 8080)
    for column in Column.allCases {
      display.column = column
      let descending = display.items(rows, isExpanded: { _ in false }).map(\.id)
      display.ascending.toggle()
      XCTAssertEqual(display.column, column)
      let sorted = display.items(rows, isExpanded: { _ in false })
      if column == .stop {
        let count = rows.filter { $0.target.schedule.deadline != nil }.count
        XCTAssertEqual(sorted.prefix(count).map(\.id), descending.prefix(count).reversed())
        XCTAssertTrue(sorted.dropFirst(count).allSatisfy { $0.next == nil })
        display.ascending = false
        XCTAssertTrue(display.items(rows, isExpanded: { _ in false }).dropFirst(count).allSatisfy { $0.next == nil })
      } else {
        XCTAssertEqual(sorted.map(\.id), descending.reversed())
      }
      display.ascending = false
    }
  }

  func testMenuFiltersBeforeGroupingAndSorting() throws {
    let rows = try multiPortSnapshot().rows
    let options = DisplayOptions(grouped: true, column: .port, ascending: false)
    let scheduled = Filter.timed.matching(rows, query: " SNOW ")
    let single = options.items(scheduled, isExpanded: { _ in false })
    XCTAssertEqual(single.count, 1)
    XCTAssertEqual(single.first?.listener?.port, 5173)
    let workers = Filter.none.matching(rows, query: "worker")
    let header = try XCTUnwrap(options.items(workers, isExpanded: { _ in false }).first)
    XCTAssertEqual(header.ports, [4100, 4101])
    XCTAssertEqual(header.memory, "96 MiB")
    let expanded = options.items(workers) { $0 == header.id }
    XCTAssertEqual(expanded.compactMap { $0.listener?.port }, [4101, 4100])
    XCTAssertEqual(Filter.protected.matching(rows, query: "").map(\.port), [5432, 7000])
    XCTAssertTrue(Filter.protected.matching(rows, query: "5173").isEmpty)
    XCTAssertEqual(Filter.all.matching(rows, query: "8442").count, 2)
    XCTAssertEqual(Filter.all.matching(rows, query: "").count, rows.count)
  }

  @MainActor func testHideProtected() throws {
    var snapshot = try Snapshot.example()
    let store = Store(preview: snapshot)
    XCTAssertFalse(store.display.showProtected)
    XCTAssertEqual(store.protectedPortCount, 2)
    XCTAssertEqual(store.portCount, 4)
    XCTAssertEqual(store.rows.map(\.port), [3000, 5173, 5174, 8080])
    XCTAssertEqual(Filter.timed.matching(store.rows, query: "").count, 3)
    XCTAssertEqual(Filter.none.matching(store.rows, query: "").count, 1)
    XCTAssertEqual(store.snapshot?.count, 6)
    store.display.showProtected = true
    XCTAssertEqual(store.portCount, 6)
    XCTAssertEqual(Filter.protected.matching(store.rows, query: "").count, 2)
    store.display.showProtected = false
    store.display.grouped = true
    store.snapshot = try multiPortSnapshot()
    let items = store.display.items(store.rows, isExpanded: { _ in false })
    XCTAssertEqual(store.portCount, 6)
    XCTAssertEqual(items.count, 4)
    XCTAssertTrue(items.allSatisfy { $0.protected == 0 })
    snapshot.targets.removeAll { $0.protectedReason == nil }
    store.snapshot = snapshot
    XCTAssertTrue(store.rows.isEmpty)
    XCTAssertEqual(store.portCount, 0)
    XCTAssertEqual(store.protectedPortCount, 2)
    store.display.showProtected = true
    XCTAssertEqual(store.rows.map(\.port), [5432, 7000])
  }

  @MainActor func testFullNameHeight() throws {
    _ = NSApplication.shared
    let target = try XCTUnwrap(multiPortSnapshot().targets.last)
    func height(_ full: Bool) -> CGFloat {
      let view = ProcessName(target: target, full: full).frame(width: 103).lineLimit(1)
      return NSHostingView(rootView: view).fittingSize.height
    }
    XCTAssertGreaterThan(height(true), height(false))
  }

  func testFixture() throws {
    let s = try Snapshot.example()
    XCTAssertEqual(s.count, 6)
    XCTAssertEqual(s.timed, 3)
    XCTAssertEqual(s.rows[1].target.scope, ":5173")
    XCTAssertEqual(s.rows[1].target.schedule.caption(s.capturedAt), "18m left")
    XCTAssertTrue(s.rows[1].matches("hollow"))
    XCTAssertEqual(s.targets.reduce(0) { $0 + ($1.rssBytes ?? 0) }, 1460 << 20)
    XCTAssertFalse(Filter.none.allows(Listener(target: s.targets[3], port: s.targets[3].ports[0])))
  }
  func testCountdownWarning() throws {
    let now = Date()
    for mode in [Mode.lease, .curfew] {
      let schedule = Schedule(mode: mode, deadline: now.addingTimeInterval(120))
      XCTAssertFalse(schedule.isDueSoon(now.addingTimeInterval(-1)))
      XCTAssertTrue(schedule.isDueSoon(now))
      XCTAssertEqual(schedule.caption(now), "2:00 left")
      XCTAssertTrue(schedule.isDueSoon(now.addingTimeInterval(120)))
      XCTAssertEqual(schedule.caption(now.addingTimeInterval(120)), "Due")
    }
    XCTAssertFalse(Schedule(mode: .none).isDueSoon(now))
  }

  @MainActor func testBadgeContrast() {
    for scheme in [ColorScheme.light, .dark] {
      var environment = EnvironmentValues()
      environment.colorScheme = scheme
      func luminance(_ color: Color) -> Float {
        let rgb = color.resolve(in: environment)
        return 0.2126 * rgb.linearRed + 0.7152 * rgb.linearGreen + 0.0722 * rgb.linearBlue
      }
      for style in [PortStyle.unlimited, .lease, .curfew, .protected, .danger] {
        let ink = luminance(style.ink)
        let fill = luminance(style.fill)
        let ratio = (max(ink, fill) + 0.05) / (min(ink, fill) + 0.05)
        XCTAssertGreaterThanOrEqual(ratio, 4.5, "\(scheme) \(style)")
        if scheme == .light { XCTAssertLessThan(ink, fill) }
        else { XCTAssertGreaterThan(ink, fill) }
      }
    }
  }

  func testTime() throws {
    let z = TimeZone(identifier: "America/New_York")!
    let d = try Date("2026-11-01T05:31:00Z", strategy: .iso8601)
    XCTAssertEqual(
      curfew(now: d, hour: 1, minute: 30, zone: z)?.ISO8601Format(), "2026-11-01T06:30:00Z")
    XCTAssertNil(
      curfew(
        now: try Date("2026-03-08T06:00:00Z", strategy: .iso8601), hour: 2, minute: 30, zone: z))
  }
  func testService() throws {
    guard ProcessInfo.processInfo.environment["LIGHTKEEPER_TEST_SOCKET"] == "1" else {
      throw XCTSkip("Opt in with a temporary service")
    }
    let c = Socket()
    let q = Request(op: "subscribe", visible: true)
    try c.open(q)
    let snap = try c.read(Snapshot.self, id: q.id)
    XCTAssertEqual(snap.source, "live")
    let next = try c.read(Snapshot.self, id: nil)
    XCTAssertGreaterThan(next.sequence, snap.sequence)
    if let id = ProcessInfo.processInfo.environment["LIGHTKEEPER_TEST_CHILD"] {
      let target = try XCTUnwrap(next.targets.first(where: { $0.id == id }))
      let request = Request(
        op: "lease", target: id, ifRevision: target.revision, durationSeconds: 2700)
      let action = Socket()
      try action.open(request)
      _ = try action.read(Receipt.self, id: request.id)
      let event = try c.read(Snapshot.self, id: nil)
      XCTAssertEqual(event.targets.first(where: { $0.id == id })?.schedule.mode, .lease)
    }
  }
  @MainActor func testMenuBarMark() throws {
    _ = NSApplication.shared
    XCTAssertFalse(LightkeeperMark.app.isTemplate)
    XCTAssertEqual(LightkeeperMark.app.size, NSSize(width: Panel.controlHeight, height: Panel.controlHeight))
    let images = [LightkeeperMark.unlit, LightkeeperMark.beacon, LightkeeperMark.dueSoon, LightkeeperMark.unavailable]
    for image in images {
      XCTAssertTrue(image.isTemplate)
      XCTAssertEqual(image.size, NSSize(width: 18, height: 18))
    }
    let drawings = try images.map { try XCTUnwrap($0.tiffRepresentation) }
    XCTAssertEqual(Set(drawings).count, images.count)
  }

  @MainActor func testUnlitMenuBar() throws {
    _ = NSApplication.shared
    let snapshot = try Snapshot.example()
    let store = Store(preview: snapshot)
    let active = MenuBarLabel(store: store)
    XCTAssertEqual(active.count, 4)
    XCTAssertTrue(active.image === LightkeeperMark.beacon)

    store.snapshot?.targets.removeAll { $0.protectedReason == nil }
    for reveal in [false, true] {
      store.display.showProtected = reveal
      let idle = MenuBarLabel(store: store)
      XCTAssertTrue(idle.image === LightkeeperMark.unlit)
      XCTAssertEqual(NSHostingView(rootView: idle).fittingSize.width, idle.image.size.width)
    }
    store.snapshot?.targets.removeAll()
    XCTAssertTrue(MenuBarLabel(store: store).image === LightkeeperMark.unlit)
    store.connected = false
    XCTAssertTrue(MenuBarLabel(store: store).image === LightkeeperMark.unavailable)
    store.connected = true
    store.snapshot = snapshot
    XCTAssertTrue(MenuBarLabel(store: store).image === LightkeeperMark.beacon)
  }

  @MainActor func testPanelSizing() throws {
    _ = NSApplication.shared
    let snapshot = try Snapshot.example()
    let store = Store(preview: snapshot)
    store.display.showProtected = true
    store.display.column = .rss
    func size<V: View>(_ view: V) -> CGSize {
      NSHostingView(rootView: view.environmentObject(store)).fittingSize
    }
    let filters = size(ListenerFilters(filter: .constant(.all), matches: snapshot.rows))
    let sort = size(SortControls(column: .constant(Column.rss), sortOptions: Column.allCases, ascending: .constant(true)))
    let options = size(ViewOptions(items: []))
    let shield = size(ProtectedVisibility())
    let action = size(Button("Set curfew") {}.buttonStyle(PanelButtonStyle(primary: true)))
    for control in [filters, sort, options, shield, action] {
      XCTAssertEqual(control.height, Panel.target, accuracy: 1)
    }
    XCTAssertGreaterThanOrEqual(Panel.target, 26)
    store.projectDisplay = ProjectDisplay(column: .memory, ascending: false, grouping: .folder)
    let groups = store.projectDisplay.sections(exampleProjects(snapshot))
    store.projectDisplay.column = .runningFirst
    let projectOptions = size(ProjectViewOptions(groups: groups))
    XCTAssertEqual(projectOptions.height, Panel.target, accuracy: 1)
    XCTAssertLessThanOrEqual(projectOptions.width, 394 - 28)
    let badge = size(ViewButton(showing: .constant(false), scope: .projects(.all, "")))
    XCTAssertEqual(badge.height, Panel.target, accuracy: 1)
    let filtered = WorkspaceNavigation(portFilter: .timed, projectFilter: .changed, fileFilter: .added)
    for section in SectionMode.allCases {
      XCTAssertEqual(size(ViewButton(showing: .constant(true), scope: filtered.scope(for: section))), badge)
    }
    let toolbar = ListenerToolbar(filter: .constant(.all), showingView: .constant(true),
      query: "", matches: snapshot.rows, items: [], compact: true)
    XCTAssertLessThanOrEqual(size(toolbar.frame(width: 394)).height, Panel.target * 2 + 6)
    XCTAssertLessThanOrEqual(shield.width, 130)
    for target in snapshot.targets {
      let badge = size(Status(t: target))
      XCTAssertLessThan(badge.height, Panel.controlHeight)
      XCTAssertLessThanOrEqual(badge.width, try XCTUnwrap(Column.stop.size))
      XCTAssertEqual(badge.width, Panel.badgeWidth)
    }
    let grouped = DisplayOptions(grouped: true).items(try multiPortSnapshot().rows, isExpanded: { _ in false })
    let group = try XCTUnwrap(grouped.first { $0.listener == nil })
    store.display.grouping = .project
    let controls = size(ViewOptions(items: grouped))
    XCTAssertEqual(controls.height, Panel.target, accuracy: 1)
    XCTAssertLessThanOrEqual(controls.width, 394 - 28)
    for open in [false, true] {
      let menu = size(GroupRow(item: group, open: open, menu: true).frame(width: 394))
      let desktop = size(GroupRow(item: group, open: open, memoryColumn: true).frame(width: 550))
      XCTAssertEqual(menu.height, Panel.target, accuracy: 1)
      XCTAssertEqual(desktop.height, Panel.target, accuracy: 1)
    }
  }

  @MainActor func testFinalProjectRowExpandsCompactList() throws {
    _ = NSApplication.shared
    let snapshot = try Snapshot.example()
    let store = Store(preview: snapshot)
    store.projects = try exampleProjects(snapshot) + [discoveredProject()]

    func panelHeight(expanded: String?) -> CGFloat {
      let host = NSHostingView(rootView: WorkspaceList(query: .constant(""), compact: true, showingView: .constant(false),
        inspect: { _ in }, expanded: .constant(expanded), filter: .constant(.all)).environmentObject(store).frame(width: 394))
      host.frame = NSRect(origin: .zero, size: host.fittingSize)
      let window = NSWindow(contentRect: host.bounds, styleMask: .borderless, backing: .buffered, defer: false)
      window.contentView = host
      window.displayIfNeeded()
      host.layoutSubtreeIfNeeded()
      window.setContentSize(host.fittingSize)
      host.layoutSubtreeIfNeeded()
      return host.fittingSize.height
    }

    for grouping in ProjectGrouping.allCases {
      store.projectDisplay.grouping = grouping
      let groups = store.projectDisplay.sections(store.projectList().matches)
      let last = try XCTUnwrap(groups.last?.items.last)
      // At minimum the folder path and action controls must fit above the footer.
      XCTAssertGreaterThanOrEqual(panelHeight(expanded: last.id) - panelHeight(expanded: nil),
        Panel.row, grouping.rawValue)
    }
  }

  @MainActor func testRender() throws {
    let s = try Snapshot.example()
    let stack = try multiPortSnapshot()
    _ = NSApplication.shared
    for dark in [false, true] {
      let store = Store(preview: s)
      func render<V: View>(_ view: V, _ name: String, _ width: CGFloat, _ height: CGFloat? = nil) throws {
        let host = NSHostingView(
          rootView: view.environmentObject(store).environment(\.colorScheme, dark ? .dark : .light)
            .frame(width: width, height: height).background(Color(nsColor: .windowBackgroundColor)))
        host.frame = CGRect(x: 0, y: 0, width: width, height: height ?? host.fittingSize.height)
        host.appearance = NSAppearance(named: dark ? .darkAqua : .aqua)
        let win = NSWindow(
          contentRect: host.bounds, styleMask: .borderless, backing: .buffered, defer: false)
        win.contentView = host
        win.appearance = host.appearance
        win.displayIfNeeded()
        host.layoutSubtreeIfNeeded()
        // The scroll view measures its children during the first layout pass.
        if height == nil {
          win.setContentSize(host.fittingSize)
          host.layoutSubtreeIfNeeded()
          XCTAssertEqual(host.bounds.width, width, accuracy: 1, name)
          if name == "menu-ports" {
            XCTAssertLessThanOrEqual(host.bounds.height, 335)
          }
        }
        let rep = try XCTUnwrap(host.bitmapImageRepForCachingDisplay(in: host.bounds))
        host.cacheDisplay(in: host.bounds, to: rep)
        if let folder = ProcessInfo.processInfo.environment["LIGHTKEEPER_CAPTURE"] {
          try rep.representation(using: .png, properties: [:])!.write(
            to: URL(fileURLWithPath: folder + "/\(name)-\(dark ? "dark":"light").png"))
        }
      }
      try render(HStack(spacing: 24) {
        MenuBarLabel(image: LightkeeperMark.unlit, count: 0, warning: "")
        MenuBarLabel(image: LightkeeperMark.beacon, count: 1, warning: "")
        MenuBarLabel(image: LightkeeperMark.beacon, count: 11, warning: "")
        MenuBarLabel(image: LightkeeperMark.dueSoon, count: 11, warning: "Stop due soon")
        MenuBarLabel(image: LightkeeperMark.unavailable, count: nil, warning: "Offline")
      }, "menu-bar", 272, 30)
      store.projects = try exampleProjects(s) + [discoveredProject()]
      try render(MenuPanel(), "menu-default", 394)
      store.hiddenProjects = [try XCTUnwrap(s.rows[1].target.projectRoot)]
      try render(MenuPanel(), "projects-hidden", 394)
      store.projectDisplay = ProjectDisplay(column: .ports, ascending: false, grouping: .folder)
      store.navigation.showingView = true
      try render(MenuPanel(), "project-folders", 394)
      try render(WorkspaceList(query: .constant(""), compact: false, showingView: .constant(true),
        inspect: { _ in }, expanded: .constant(nil), filter: .constant(.all)), "project-folders-narrow", 490, 440)
      let folder = try XCTUnwrap(store.projects.first { $0.pinned }?.folder)
      store.setFolderHidden(folder, hidden: true)
      store.navigation.showingView = false
      try render(MenuPanel(), "hidden-folder", 394)
      store.showHiddenProjects = true
      try render(WorkspaceList(query: .constant(""), compact: true, showingView: .constant(false), inspect: { _ in },
        expanded: .constant(s.rows[1].target.projectRoot), filter: .constant(.all)), "revealed-folder", 394)
      store.setFolderHidden(folder, hidden: false)
      store.showHiddenProjects = false
      store.projectDisplay.grouping = .activity
      store.navigation.showingView = true
      try render(MenuPanel(), "project-activity", 394)
      store.projectDisplay = ProjectDisplay()
      store.showHiddenProjects = true
      try render(WorkspaceList(query: .constant(""), compact: true, showingView: .constant(false), inspect: { _ in },
        expanded: .constant(s.rows[1].target.projectRoot), filter: .constant(.all)), "projects-revealed", 394)
      store.hiddenProjects = []
      store.showHiddenProjects = false
      try render(WorkspaceList(query: .constant(""), compact: true, showingView: .constant(false), inspect: { _ in },
        expanded: .constant(nil), filter: .constant(.changed)), "projects-changed", 394)
      store.projectDisplay = ProjectDisplay(column: .changes, ascending: false, grouping: .gitStatus)
      try render(MenuPanel(), "project-status", 394)
      store.measureFolder(try XCTUnwrap(s.rows[1].target.projectRoot))
      try render(WorkspaceList(query: .constant(""), compact: true, showingView: .constant(false), inspect: { _ in },
        expanded: .constant(s.rows[1].target.projectRoot), filter: .constant(.all)), "project-details", 394)
      let repo = try XCTUnwrap(store.projects.first { $0.pinned })
      store.loadGitDetails(repo)
      try render(GitOverview(project: repo, status: try XCTUnwrap(repo.git), inspector: true,
        filesOpen: true, historyOpen: true).padding(), "git-files", 390)
      store.navigation.showingView = false
      try render(Desktop(), "projects-desktop", 940, 530)
      store.navigation.showingView = true
      try render(Desktop(), "projects-desktop-options", 940, 530)
      store.navigation.showingView = false
      try render(Desktop(), "projects-small", 490, 440)
      store.files.items = [
        DeveloperFile(path: "/Users/demo/Developer/Snowshift/.env.local", tool: "", added: true, available: true),
        DeveloperFile(path: "/Users/demo/.npmrc", tool: "npm", added: false, available: true),
        DeveloperFile(path: "/opt/homebrew/etc/npmrc", tool: "npm global", added: false, available: true),
        DeveloperFile(path: "/Users/demo/.gitconfig", tool: "Git", added: false, available: true),
        DeveloperFile(path: "/Users/demo/.ssh/config", tool: "SSH", added: false, available: true),
        DeveloperFile(path: "/Users/demo/.zshrc", tool: "Zsh", added: false, available: true),
      ]
      store.navigation.section = .files
      for index in store.files.items.indices {
        store.files.items[index].sizeBytes = [150, 0, 512, 1710, 590, 2755000][index]
        store.files.items[index].modifiedAt = s.capturedAt.timeIntervalSince1970 - [720, 300, 52200, 90000, 1800, 39600][index]
      }
      store.files.items[1].pinned = true
      try render(MenuPanel(), "menu-files", 394)
      store.navigation.fileFilter = .added
      try render(MenuPanel(), "menu-files-filtered", 394)
      store.navigation.fileFilter = .all
      try render(Desktop(), "desktop-files", 940, 530)
      let configs = store.files.items
      store.files.items += [
        DeveloperFile(path: "/Users/demo/.agents/skills/code-review/SKILL.md", tool: "Shared Skills",
          added: false, available: true, pinned: true, kind: "Skill"),
        DeveloperFile(path: "/Users/demo/.claude/CLAUDE.md", tool: "Claude Code",
          added: false, available: true, kind: "Instructions"),
        DeveloperFile(path: "/Users/demo/.claude/skills/release-notes/SKILL.md", tool: "Claude Code",
          added: false, available: true, kind: "Skill"),
        DeveloperFile(path: "/Users/demo/.codex/config.toml", tool: "Codex",
          added: false, available: true, kind: "Settings"),
        DeveloperFile(path: "/Users/demo/.cursor/rules/testing.mdc", tool: "Cursor",
          added: false, available: true, kind: "Rule"),
        DeveloperFile(path: "/Users/demo/.gemini/GEMINI.md", tool: "Gemini CLI",
          added: false, available: true, kind: "Instructions"),
        DeveloperFile(path: "/Users/demo/.copilot/copilot-instructions.md", tool: "GitHub Copilot",
          added: false, available: true, kind: "Instructions"),
      ]
      store.navigation.fileFilter = .ai
      try render(MenuPanel(), "menu-ai-tools", 394)
      try render(Desktop(), "desktop-ai-tools", 940, 530)
      let skill = FileTemplate(id: "shared-skill", tool: "Shared Skills", kind: "Skill",
        path: "/Users/demo/.agents/skills", suffix: "/SKILL.md")
      try render(FileList(library: store.files, query: .constant(""), showingView: .constant(false),
        compact: true, filter: .constant(.ai), creating: skill), "ai-create", 394)
      store.files.items = configs
      store.fileDisplay = FileDisplay(column: .name, grouping: .source)
      store.navigation.showingView = true
      store.navigation.fileFilter = .all
      try render(MenuPanel(), "menu-file-options", 394)
      try render(Desktop(), "desktop-file-options", 490, 420)
      try render(Desktop(), "desktop-files-wide", 940, 530)
      store.fileDisplay.grouping = .folder
      store.files.items.append(DeveloperFile(path: "/Users/demo/Developer/missing", tool: "", added: true, available: false))
      store.navigation.showingView = false
      try render(Desktop(), "files-small", 490, 420)
      store.navigation.section = .ports
      try render(MenuPanel(expanded: s.rows[1].id), "menu", 394)
      try render(Desktop(selected: s.rows[1].id), "desktop", 940, 530)
      try render(Desktop(selected: s.rows.last?.id), "desktop-small", 810, 420)
      try render(MenuPanel(expanded: s.rows[2].id), "menu-curfew", 394)
      let stopping = try XCTUnwrap(s.rows.first { $0.target.protectedReason == nil && $0.target.schedule.mode == .none })
      store.snapshot?.stopping = [
        StopProgress(target: stopping.target.id, owner: stopping.target.owner, scope: stopping.target.scope)
      ]
      try render(MenuPanel(expanded: stopping.id), "menu-stopping", 394)
      try render(Desktop(selected: stopping.id), "desktop-stopping", 940, 530)
      store.snapshot = s
      try render(MenuPanel(), "menu-ports", 394)
      store.navigation.showingView = true
      try render(MenuPanel(), "menu-options", 394)
      try render(ScheduleEditor(s.rows[1].target, now: store.now, editing: true).padding(), "lease-editor", 320)
      try render(ScheduleEditor(s.rows[2].target, now: store.now, editing: true).padding(), "curfew-editor", 320)
      try render(Desktop(selected: s.rows[1].id), "desktop-options", 940, 530)
      store.display.showProtected = true
      store.portPins = [PortPin(s.rows[1])]
      store.navigation.showingView = false
      store.navigation.portFilter = .pinned
      try render(MenuPanel(), "menu-pinned", 394)
      store.navigation.portFilter = .all
      try render(MenuPanel(), "menu-revealed", 394)
      store.snapshot = try protectedAppSnapshot()
      try render(MenuPanel(), "menu-app-group", 394)
      try render(Desktop(selected: "app:editor"), "desktop-app-group", 940, 530)
      store.snapshot = s
      try render(Desktop(), "desktop-pinned", 490, 500)
      store.portPins = []
      try render(MenuPanel(expanded: s.rows[3].id), "menu-copy-address", 394)
      try render(Desktop(selected: s.rows[3].id), "desktop-protected", 940, 530)
      try render(Desktop(selected: s.rows[4].id), "desktop-network", 940, 530)
      store.connected = false
      try render(MenuPanel(), "menu-offline", 394)
      store.connected = true
      try render(Desktop(selected: s.rows[1].id), "narrow-revealed", 490, 610)
      let deadline = try XCTUnwrap(s.rows[1].target.schedule.deadline)
      store.snapshot = Snapshot(
        schema: s.schema, source: s.source, sequence: s.sequence,
        capturedAt: deadline.addingTimeInterval(-89), partial: false, targets: s.targets,
        notice: nil)
      try render(MenuPanel(), "menu-warning", 394)
      store.snapshot = stack
      store.display = DisplayOptions(grouped: true, fullProcess: true, showProtected: true)
      let key = s.rows[1].groupID
      try render(MenuPanel(), "menu-full", 394)
      try render(MenuPanel(expanded: s.rows[1].id), "menu-group-links", 394)
      try render(Desktop(selected: key), "desktop-full", 1000, 650)
      try render(Desktop(selected: key), "narrow-full", 490, 610)
      store.display.column = .rss
      store.display.ascending = false
      store.groupExpansion.setAll(expanded: false)
      store.portPins = [PortPin(s.rows[1])]
      store.navigation.showingView = true
      try render(MenuPanel(), "menu-groups", 394)
      try render(Desktop(), "desktop-groups-narrow", 490, 420)
      store.groupExpansion.setAll(expanded: true)
      store.display.fullProcess = false
      try render(Desktop(selected: key), "desktop-groups", 1000, 500)
      store.display.fullProcess = true
      store.portPins = []
      store.navigation.showingView = false
      try render(MenuPanel(), "menu-group-memory", 394)
      store.navigation.portQuery = "worker"
      store.navigation.portFilter = .none
      try render(MenuPanel(), "menu-search", 394)
      store.navigation.portQuery = ""
      store.navigation.portFilter = .all
      try render(Desktop(selected: key), "desktop-sort", 810, 420)
      store.navigation.portQuery = "worker"
      store.navigation.portFilter = .protected
      try render(MenuPanel(), "menu-empty", 394)
      store.display.showProtected = false
      store.navigation.portQuery = ""
      store.navigation.portFilter = .all
      try render(MenuPanel(), "menu-filtered", 394)
      try render(Desktop(selected: key), "desktop-filtered", 490, 440)
      var onlyProtected = s
      onlyProtected.targets.removeAll { $0.protectedReason == nil }
      store.snapshot = onlyProtected
      try render(MenuPanel(), "menu-only-protected", 394)
    }
  }
}
