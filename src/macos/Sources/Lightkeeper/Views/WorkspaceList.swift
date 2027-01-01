import SwiftUI

struct WorkspaceTabs: View {
  @Binding var section: SectionMode
  var body: some View {
    HStack(spacing: 1) {
      ForEach(SectionMode.allCases, id: \.self) { tab in
        Button { section = tab } label: {
          Text(tab.rawValue).padding(.horizontal, 9).segment(selected: section == tab)
        }.buttonStyle(.plain).accessibilityAddTraits(section == tab ? .isSelected : [])
      }
    }.segmentTrack().fixedSize().accessibilityElement(children: .contain)
      .accessibilityLabel("Workspace")
  }
}

enum ProjectFilter: String, CaseIterable {
  case all = "All", running = "Running", changed = "Changed", pinned = "Pinned"
  func allows(_ project: Project) -> Bool {
    switch self {
    case .all: return true
    case .running: return !project.ports.isEmpty
    case .changed: return (project.git?.changeCount ?? 0) > 0
    case .pinned: return project.pinned
    }
  }
}

struct WorkspaceList: View {
  @EnvironmentObject var store: Store
  @Binding var query: String
  let compact: Bool
  @Binding var showingView: Bool
  let inspect: (Listener) -> Void
  @Binding var expanded: String?
  @Binding var filter: ProjectFilter
  @State private var height: CGFloat?
  @State private var hover: String?

  private var refreshHelp: String {
    let label = "Refresh projects and Git status (⌘R)"
    guard let updated = store.projectsUpdated else { return label }
    return label + " · Last checked " + updated.formatted(date: .omitted, time: .standard)
  }

  var body: some View {
    let (matches, hiddenCount) = store.projectList(query: query.trimmingCharacters(in: .whitespacesAndNewlines))
    let items = matches.filter(filter.allows)
    let grouping = store.projectDisplay.grouping
    let groups = store.projectDisplay.sections(items)
    let incomplete = filter == .changed && matches.contains { $0.git != nil && $0.git?.changeCount == nil }
    VStack(spacing: 0) {
      ListToolbar(scope: .projects(filter, query), compact: compact, showingView: $showingView) {
        FilterButtons(choices: ProjectFilter.allCases, selection: $filter) { choice in
          matches.filter(choice.allows).count
        } hint: { choice in
          choice == .changed ? "Local Git changes, including idle repositories" : "Idle means no visible ports"
        }
      } actions: {
        if hiddenCount > 0 {
          let shown = store.showHiddenProjects
          let action = shown ? "Show visible projects only" : "Show hidden projects"
          Button {
            store.showHiddenProjects.toggle()
            if !shown {
              filter = .all
              store.loadProjects()
            }
          } label: {
            HStack(spacing: 4) {
              Image(systemName: shown ? "eye.fill" : "eye.slash").font(Panel.icon)
              Text("\(hiddenCount)").monospacedDigit()
            }.foregroundStyle(shown ? Color.brand : Color.detail)
              .frame(minWidth: Panel.target, minHeight: Panel.target).contentShape(Rectangle())
          }.buttonStyle(.plain).accessibilityLabel("\(action) (\(hiddenCount))").help(action)
        }
        ProjectFolders(compact: compact)
        Button { store.loadProjects() } label: {
          if store.loadingProjects {
            ProgressView().controlSize(.small).frame(width: Panel.target, height: Panel.target)
              .accessibilityLabel("Loading projects")
          } else {
            Image(systemName: "arrow.clockwise").panelIcon()
          }
        }.buttonStyle(.plain).help(refreshHelp)
          .accessibilityLabel("Refresh projects and Git status").keyboardShortcut("r")
          .disabled(store.loadingProjects)
      } options: {
        ProjectViewOptions(groups: groups)
      }
      if incomplete && !store.loadingProjects && store.projectError == nil && !items.isEmpty {
        Text("Some Git checks are incomplete. Refresh to retry.")
          .font(Panel.detail).foregroundStyle(Color.detail).padding(6)
      }
      if let error = store.projectError {
        Text(error).font(Panel.detail).foregroundStyle(PortStyle.danger.ink).padding(10)
      }
      if items.isEmpty {
        VStack(spacing: 5) {
          if store.loadingProjects {
            Text("Reading local worktrees…")
          } else if !store.showHiddenProjects && hiddenCount > 0 && matches.isEmpty && query.isEmpty {
            Text("All projects hidden").font(Panel.heading)
            Button("Show hidden projects") {
              store.showHiddenProjects = true
              filter = .all
              store.loadProjects()
            }.buttonStyle(.link).font(Panel.control)
          } else if store.projectError == nil && incomplete {
            Text("Some Git checks are incomplete").font(Panel.heading)
            Text("Choose All to review them or refresh to retry.").font(Panel.detail).foregroundStyle(Color.detail)
          } else if store.projectError == nil && filter == .changed && query.isEmpty {
            Text("No local changes").font(Panel.heading)
            Text("Choose All to see every visible project.").font(Panel.detail).foregroundStyle(Color.detail)
          } else if store.projectError == nil {
            Text(!query.isEmpty ? "No matches" :
              filter == .pinned ? "No pinned projects" : filter == .running ? "No running projects" : "No projects found")
              .font(Panel.heading)
            Text(!query.isEmpty ? "Try a project, branch or port." : filter == .running ?
              "Start a server or choose All to see idle projects." : "Use Folders to rescan or add a project.")
              .font(Panel.detail).foregroundStyle(Color.detail)
          }
          if !store.loadingProjects && (!query.isEmpty || filter != .all) {
            Button("Clear filters") { query = ""; filter = .all }.buttonStyle(.link).font(Panel.control)
          }
        }.padding(.vertical, 16).frame(maxWidth: .infinity, maxHeight: compact ? nil : .infinity)
      } else {
        if compact {
          projectList(groups, count: items.count, grouping: grouping, selection: nil)
        } else {
          GeometryReader { geometry in
            let split = geometry.size.width >= 780
            let visible = groups.filter { store.groupExpansion[.projects(grouping), $0.id] }.flatMap(\.items)
            let active = visible.first { $0.id == expanded } ?? visible.first
            HStack(spacing: 0) {
              projectList(groups, count: items.count, grouping: grouping, selection: split ? active?.id : nil)
                .frame(maxWidth: .infinity)
              if split, let active {
                Divider()
                ScrollView {
                  ProjectDetail(project: active, inspector: true, inspect: inspect)
                    .padding(16)
                }.id(active.id).frame(width: min(510, geometry.size.width * 0.49))
                  .background(Color.primary.opacity(0.025))
              }
            }
          }
        }
      }
      if !compact {
        Divider()
        Health {
          Text("\(items.count) project\(items.count == 1 ? "" : "s")").monospacedDigit()
        }
      }
    }
    .onChange(of: query) {
      if !query.isEmpty { store.groupExpansion.reveal(.projects(grouping), ids: groups.map(\.id)) }
    }
    .onChange(of: filter) {
      if filter != .all { store.groupExpansion.reveal(.projects(grouping), ids: groups.map(\.id)) }
    }
    .onChange(of: store.showHiddenProjects) { store.groupExpansion.reveal(.projects(grouping), ids: groups.map(\.id)) }
    .onAppear { store.loadProjects(); store.loadPortPins() }
    .onChange(of: store.display.showProtected) { store.loadProjects() }
  }

  private func projectList(_ groups: [ProjectSection], count: Int, grouping: ProjectGrouping,
    selection: String?) -> some View {
    ScrollViewReader { proxy in
      ScrollView {
        // Short menus need the exact height of the last expanded row.
        // Keep long lists lazy, including when a group contains many repos.
        Group {
          if count <= 12 {
            VStack(spacing: 0) { projectRows(groups, grouping: grouping, selection: selection) }
          } else {
            LazyVStack(spacing: 0) { projectRows(groups, grouping: grouping, selection: selection) }
          }
        }.onGeometryChange(for: CGFloat.self) { $0.size.height.rounded(.up) } action: {
          height = $0
        }
      }.frame(height: compact ? min(height ?? CGFloat(count) * 50, 480) : nil)
        .onChange(of: expanded) {
          if let expanded { DispatchQueue.main.async { proxy.scrollTo(expanded) } }
        }
        .onChange(of: height) { before, after in
          // The compact window can resize a layout pass after the click.
          if compact, let expanded, let before, let after, before < 480, after > before {
            DispatchQueue.main.async { proxy.scrollTo(expanded) }
          }
        }
    }
  }

  @ViewBuilder private func projectRows(_ groups: [ProjectSection], grouping: ProjectGrouping, selection: String?) -> some View {
    ForEach(groups) { group in
      let closed = !store.groupExpansion[.projects(grouping), group.id]
      if grouping != .none {
        ProjectGroupHeader(group: group, grouping: grouping, closed: closed) {
          store.groupExpansion[.projects(grouping), group.id].toggle()
        }
      }
      if !closed {
        ForEach(group.items) { project in
          VStack(spacing: 0) {
            projectRow(project, selection: selection)
            if project.id != group.items.last?.id { Divider().padding(.horizontal, 13) }
          }.id(project.id)
        }
      }
    }
  }

  private func projectRow(_ p: Project, selection: String?) -> some View {
    let open = (selection ?? expanded) == p.id
    let inline = open && selection == nil
    return VStack(spacing: 0) {
      Button { expanded = inline ? nil : p.id } label: {
        ProjectLine(project: p, split: selection != nil, open: open)
          .padding(.horizontal, 4).padding(.top, 1).padding(.bottom, inline ? 0 : 1)
          .frame(maxWidth: .infinity).contentShape(Rectangle())
      }.buttonStyle(.plain)
        .modifier(RowPin(pinned: p.pinned, name: p.name, enabled: !store.loadingProjects,
          eligible: p.git != nil || p.pinned, symbol: store.isHidden(p) ? "eye.slash" : "folder") {
            store.togglePin(p)
          })
        .accessibilityAddTraits(open ? .isSelected : [])
        .contextMenu {
          if p.pinned || p.git != nil {
            Button(p.pinned ? "Unpin" : "Pin") { store.togglePin(p) }
              .disabled(store.loadingProjects)
          }
          if let folder = store.hiddenFolder(containing: p.path) {
            Button("Unhide folder \((folder as NSString).abbreviatingWithTildeInPath)") {
              store.setFolderHidden(folder, hidden: false)
            }.disabled(store.loadingProjects)
          } else {
            Button(store.hiddenProjects.contains(p.path) ? "Unhide project" : "Hide project") {
              store.toggleHidden(p)
            }.disabled(store.loadingProjects)
          }
        }
        .onHover { hover = $0 ? p.id : nil }
        .accessibilityHint(inline ? "Collapse project" : "Show project details")
      if inline {
        ProjectDetail(project: p, inspect: inspect)
          .padding(.horizontal, 14).padding(.bottom, 11)
      }
    }.background {
      // Inset only the highlight. The button reaches the divider and footer.
      Panel.shape.fill(open ? Color.brand.opacity(0.075) :
        hover == p.id ? Panel.surface : Color.clear)
        .padding(.horizontal, 4).padding(.vertical, 2).allowsHitTesting(false)
    }
  }
}

private struct ProjectFolders: View {
  @EnvironmentObject var store: Store
  let compact: Bool
  var body: some View {
    Menu {
      Button("Rescan projects") { store.loadProjects(change: ["rescan"]) }
      Button("Add project…") { store.chooseProject() }
      Divider()
      Button("Hide folder…") { store.chooseProject(action: .hide) }
      if !store.hiddenFolders.isEmpty {
        Menu("Hidden folders") {
          Section("Select to unhide") {
            ForEach(store.hiddenFolders.sorted(), id: \.self) { path in
              Button((path as NSString).abbreviatingWithTildeInPath) {
                store.setFolderHidden(path, hidden: false)
              }
            }
          }
        }
      }
      Menu("Exclusions") {
        Button("Exclude folder…") { store.chooseProject(action: .exclude) }
        if !store.excludedFolders.isEmpty {
          Section("Select to include again") {
            ForEach(store.excludedFolders, id: \.self) { path in
              Button((path as NSString).abbreviatingWithTildeInPath) {
                store.loadProjects(change: ["folders", "include", path])
              }
            }
          }
        }
      }
      Menu("Search locations") {
        Section(store.automaticFolders ? "Home folder" : "Custom folders") {
          if store.searchFolders.isEmpty { Text("None") }
          ForEach(store.searchFolders, id: \.self) { path in
            Menu(path == NSHomeDirectory() ? "Home (~)" : (path as NSString).abbreviatingWithTildeInPath) {
              Button("Remove from search") {
                store.loadProjects(change: ["folders", "remove", path])
              }
            }
          }
        }
        Button("Add search folder…") { store.chooseProject(action: .search) }
        if !store.automaticFolders {
          Button("Use home folder only") { store.loadProjects(change: ["folders", "reset"]) }
        }
      }
    } label: {
      ViewThatFits(in: .horizontal) {
        if !compact {
          HStack(spacing: 4) {
            Image(systemName: "folder.badge.plus").font(Panel.icon)
            Text("Folders").font(Panel.control)
          }.fixedSize()
        }
        Image(systemName: "folder.badge.plus").panelIcon()
      }.frame(height: Panel.target).contentShape(Rectangle())
    }.menuStyle(.button).menuIndicator(.hidden).buttonStyle(.plain).foregroundStyle(Color.brand)
      .disabled(store.loadingProjects || store.snapshot?.source == "demo")
      .accessibilityLabel("Project folders").help("Rescan, add a project or manage exclusions")
  }
}

private struct ProjectLine: View {
  @EnvironmentObject var store: Store
  let project: Project
  let split, open: Bool

  var body: some View {
    let p = project
    HStack(spacing: 8) {
      Color.clear.frame(width: 15, height: 15).accessibilityHidden(true)
      VStack(alignment: .leading, spacing: 3) {
        HStack(spacing: 7) {
          if p.pinned && store.isHidden(p) {
            Image(systemName: "eye.slash").font(Panel.caption).accessibilityLabel("Hidden project")
          }
          Text(p.name).font(Panel.heading).help(p.path)
          if let git = p.git {
            if let edit = git.lastEdit, store.projectDisplay.activeColumn != .activity || git.latest == nil {
              let date = Date(timeIntervalSince1970: edit)
              Text("Edited \(date.age(at: store.now))").font(Panel.caption).foregroundStyle(Color.detail)
                .fixedSize().help("Latest modified file in local changes · \(date.formatted())")
            } else if let commit = git.latest {
              Text("Commit \(commit.age(store.now))").font(Panel.caption).foregroundStyle(Color.detail)
                .fixedSize().help("Last commit · \(commit.date.formatted())\n\(commit.author) · \(commit.subject)")
                .accessibilityLabel("Last commit \(commit.age(store.now))")
            }
          }
        }
        HStack(spacing: 4) {
          if store.projectDisplay.grouping == .branch {
            Text((p.folder as NSString).abbreviatingWithTildeInPath)
              .truncationMode(.middle).help(p.folder)
          } else if !p.branch.isEmpty {
            Image(systemName: "arrow.triangle.branch")
            Text(p.branch).truncationMode(.middle).help(p.branch)
          } else { Text(p.path).truncationMode(.middle) }
          if p.git?.missingUpstream == true {
            Image(systemName: "exclamationmark.triangle").foregroundStyle(PortStyle.protected.ink)
              .help("Tracking ref unavailable")
          } else if let g = p.git, g.changeCount != nil && g.upstream.isEmpty {
            Image(systemName: "circle.dashed").help("No upstream").accessibilityLabel("No upstream")
          } else if let g = p.git, g.ahead + g.behind > 0 {
            HStack(spacing: 4) {
              if g.ahead > 0 { Text("↑\(g.ahead)") }
              if g.behind > 0 { Text("↓\(g.behind)") }
            }.foregroundStyle(g.ahead > 0 && g.behind > 0 ? PortStyle.protected.ink : Color.brand).fixedSize().help("Ahead and behind \(g.upstream) at last fetch")
          }
        }.font(Panel.caption).foregroundStyle(Color.detail)
      }.frame(maxWidth: .infinity, alignment: .leading)
      VStack(alignment: .trailing, spacing: 3) {
        if let g = p.git {
          Text(g.summary).foregroundStyle(g.color).font(Panel.control).help(g.summary)
        } else { Text("Local folder").font(Panel.control).foregroundStyle(Color.detail) }
        if p.ports.isEmpty && store.projectDisplay.grouping != .folder && store.projectDisplay.grouping != .branch {
          Text("Idle · " + (p.folder as NSString).lastPathComponent)
            .font(Panel.caption).foregroundStyle(Color.detail).truncationMode(.middle).help(p.folder)
        } else {
          Text(p.portCount + (p.rssBytes == nil ? "" : " · " + p.memory))
            .font(Panel.caption).foregroundStyle(Color.detail).truncationMode(.middle)
        }
      }.frame(width: 124, alignment: .trailing)
      Image(systemName: split ? "chevron.right" : open ? "chevron.up" : "chevron.down")
        .font(Panel.chevron).foregroundStyle(Color.detail).frame(width: 10)
    }.lineLimit(1).monospacedDigit().padding(.horizontal, 9).padding(.vertical, 6)
      .frame(minHeight: Panel.row)
  }
}

private struct ProjectDetail: View {
  @EnvironmentObject var store: Store
  let project: Project
  var inspector = false
  let inspect: (Listener) -> Void

  var body: some View {
    let p = project
    let rows = store.rows.filter(p.includes)
    VStack(alignment: .leading, spacing: inspector ? 10 : 6) {
      if inspector {
        HStack {
          Text(p.name).font(Panel.title).lineLimit(1)
          Spacer()
          if let git = p.git { Text(git.summary).foregroundStyle(git.color).font(Panel.control) }
        }
      }
      Text(p.path).textSelection(.enabled).lineLimit(2).truncationMode(.middle)
        .font(Panel.caption.monospaced()).foregroundStyle(Color.detail).help(p.path)
      ProjectSizeLine(path: p.path)
      if let git = p.git {
        GitOverview(project: p, status: git, inspector: inspector)
          .id(p.branch)
      }
      if !rows.isEmpty {
        Divider()
        if inspector {
          HStack {
            Text("Ports").font(Panel.heading)
            Spacer()
            Text(p.portCount + " · " + p.memory).font(Panel.caption).foregroundStyle(Color.detail)
          }
        }
      }
      ForEach(rows) { row in
        Button { inspect(row) } label: {
          HStack(spacing: 8) {
            Text(":" + String(row.port)).font(Panel.port).foregroundStyle(row.target.portStyle.ink)
              .frame(width: 52, alignment: .leading)
            if row.pinned {
              Image(systemName: "pin.fill").font(Panel.caption).foregroundStyle(Color.brand)
                .accessibilityLabel("Pinned")
            }
            Text(row.target.executable ?? row.target.owner).font(Panel.detail)
            Spacer(minLength: 0)
            ProcessUptime(target: row.target)
            Status(t: row.target)
            Image(systemName: "chevron.right").font(Panel.chevron).foregroundStyle(Color.detail)
          }.lineLimit(1).frame(height: Panel.target).contentShape(Rectangle())
        }.buttonStyle(.plain).help("Inspect this listener in Ports")
          .contextMenu { ListenerActions(row: row) }
      }
      HStack(spacing: 5) {
        FolderActions(path: p.path)
        Spacer(minLength: 0)
        if let folder = store.hiddenFolder(containing: p.path) {
          Menu {
            Button("Unhide folder \((folder as NSString).abbreviatingWithTildeInPath)") {
              store.setFolderHidden(folder, hidden: false)
            }
          } label: {
            Label("Hidden", systemImage: "eye.slash").font(Panel.control)
          }.menuStyle(.button).disabled(store.loadingProjects)
            .help("Hidden by \(folder)")
        } else {
          Button(store.hiddenProjects.contains(p.path) ? "Unhide" : "Hide") {
            store.toggleHidden(p)
          }.disabled(store.loadingProjects)
            .help("Change visibility in Projects. Ports and schedules stay unchanged.")
        }
        if p.pinned || p.git != nil {
          Button(p.pinned ? "Unpin" : "Pin") {
            store.togglePin(p)
          }.disabled(store.loadingProjects)
        }
      }.buttonStyle(PanelButtonStyle())
    }.frame(maxWidth: .infinity, alignment: .leading)
  }
}

private struct ProjectSizeLine: View {
  @EnvironmentObject private var store: Store
  let path: String

  var body: some View {
    let result = store.projectSizes[path]
    HStack(spacing: 6) {
      Label("Folder size", systemImage: "folder").foregroundStyle(Color.detail)
      Spacer(minLength: 4)
      if store.measuringProject == path {
        ProgressView().controlSize(.small)
        Text("Measuring…").foregroundStyle(Color.detail)
      } else {
        switch result {
        case .measured(let size):
          Text(size.label).monospacedDigit().lineLimit(1)
            .help("\(size.bytes.formatted()) bytes" + (size.partial ? " · Some paths could not be counted" : ""))
        case .failed(let message):
          Text("Unavailable").foregroundStyle(PortStyle.protected.ink).help(message)
        case nil: EmptyView()
        }
        Button { store.measureFolder(path) } label: {
          if result == nil { Text("Calculate") }
          else { Image(systemName: "arrow.clockwise").frame(width: 20, height: 18) }
        }.buttonStyle(.link).disabled(store.measuringProject != nil)
          .accessibilityLabel(result == nil ? "Calculate folder size" : "Recalculate folder size")
          .help("Includes Git, dependencies and build files. Skips symbolic links.")
      }
    }.font(Panel.caption).frame(minHeight: 18)
  }
}
