import SwiftUI

struct GitOverview: View {
  @EnvironmentObject private var store: Store
  let project: Project
  let status: GitStatus
  let inspector: Bool
  @State var filesOpen = false
  @State var historyOpen = false
  @State private var limit = 6
  @State private var confirming = false
  @State private var message: String?

  private var detail: GitDetails? {
    if case .ready(let d) = store.gitDetails[project.id], d.branch == project.branch { return d }
    return nil
  }

  var body: some View {
    let git = detail?.status ?? status
    VStack(alignment: .leading, spacing: inspector ? 10 : 6) {
      if status.changeCount == nil {
        Text(status.summary + " · Refresh to retry").foregroundStyle(Color.detail)
      } else {
        branch(git)
        if inspector { Divider() }
        if git.changed > 0 {
          VStack(alignment: .leading, spacing: 6) {
            disclosure(detail.map { "Changed files (\($0.files.count))" } ?? "Changed files", open: $filesOpen) {
              if let total = detail?.total {
                LineCounts(lines: total).help("Net tracked text edits against HEAD, excluding conflicts")
              } else {
                Text("\(git.changed)").foregroundStyle(git.color)
              }
            }
            ChangeBar(status: git)
            if filesOpen, let files = detail?.files {
              VStack(spacing: 0) {
                ForEach(Array(files.prefix(limit).enumerated()), id: \.offset) { _, file in
                  GitFileRow(change: file, root: project.path, now: store.now)
                }
              }
              if files.count > limit {
                Button("Show \(min(50, files.count - limit)) more · \(files.count) files") { limit += 50 }
                  .buttonStyle(.link)
              }
            }
          }
        } else if !inspector {
          Text("Working tree clean").foregroundStyle(PortStyle.unlimited.ink)
        }
        if let latest = git.latest {
          VStack(alignment: .leading, spacing: 5) {
            disclosure(historyOpen ? "Recent commits" : "Last commit", open: $historyOpen) {
              if !historyOpen { Text(latest.age(store.now)).foregroundStyle(Color.detail) }
            }
            ForEach(historyOpen ? (detail?.commits ?? [latest]) : [latest], id: \.hash) { commit in
              commitRow(commit)
            }
          }
        } else {
          Text("No commit information").foregroundStyle(Color.detail)
        }
        if filesOpen || historyOpen {
          if case .failed(let reason) = store.gitDetails[project.id] {
            Text(reason).foregroundStyle(PortStyle.danger.ink)
          } else if let detail {
            if let warning = detail.warning, !warning.isEmpty { Text(warning).foregroundStyle(Color.detail) }
          } else {
            Text("Reading Git details…").foregroundStyle(Color.detail)
          }
        }
        if let message { Text(message).foregroundStyle(Color.detail) }
      }
    }.font(Panel.caption).monospacedDigit()
      .onChange(of: store.projectsUpdated, initial: true) {
        if filesOpen || historyOpen { store.loadGitDetails(project) }
      }
  }

  private func disclosure<Content: View>(_ label: String, open: Binding<Bool>,
    @ViewBuilder trailing: () -> Content) -> some View {
    Button {
      open.wrappedValue.toggle()
      if open.wrappedValue { store.loadGitDetails(project) }
    } label: {
      HStack(spacing: 6) {
        Image(systemName: open.wrappedValue ? "chevron.down" : "chevron.right")
          .font(Panel.chevron).foregroundStyle(Color.brand).frame(width: 9)
        Text(label).font(inspector ? Panel.heading : Panel.control)
        Spacer()
        trailing()
      }.frame(minHeight: 22).contentShape(Rectangle())
    }.buttonStyle(.plain).accessibilityValue(open.wrappedValue ? "Expanded" : "Collapsed")
  }

  private func branch(_ g: GitStatus) -> some View {
    VStack(alignment: .leading, spacing: 3) {
      HStack(spacing: 6) {
        Button {
          let board = NSPasteboard.general
          board.clearContents()
          message = board.setString(project.branch, forType: .string) ? "Branch copied" : "Could not copy branch"
        } label: {
          HStack(spacing: 5) {
            Image(systemName: "arrow.triangle.branch")
            Text(project.branch).truncationMode(.middle)
            Image(systemName: "doc.on.doc")
          }.frame(minHeight: 22).contentShape(Rectangle())
        }.buttonStyle(.plain).help("Copy \(project.branch)").accessibilityLabel("Copy branch \(project.branch)")
        Spacer(minLength: 0)
        if let remote = g.remote {
          if let web = remote.web, let url = URL(string: web) {
            Link(destination: url) {
              Label(url.host == "github.com" ? "GitHub" : "GitLab", systemImage: "arrow.up.right")
            }.fixedSize().help(web).disabled(store.snapshot?.source == "demo")
          }
          if remote.canFetch {
            Button("Fetch…") { confirming = true }.buttonStyle(PanelButtonStyle())
              .disabled(store.loadingProjects || store.snapshot?.source != "live")
              .help("Fetch \(remote.name) from \(remote.destination)")
              .confirmationDialog("Fetch from \(remote.name)?", isPresented: $confirming) {
                Button("Fetch") {
                  store.loadProjects(change: ["git", "fetch", project.path, remote.name, remote.destination, "--yes"])
                }
                Button("Cancel", role: .cancel) {}
              } message: {
                Text("\(remote.destination)\nUpdates remote-tracking branches. Your files and local branches stay unchanged.")
              }
          }
        }
      }.font(Panel.control).foregroundStyle(Color.brand).lineLimit(1)
      HStack(spacing: 6) {
        Text(g.upstream.isEmpty ? "No upstream" : g.upstream)
          .foregroundStyle(Color.detail).truncationMode(.middle)
        if !g.upstream.isEmpty {
          if g.missingUpstream == true {
            Text("Tracking ref unavailable").foregroundStyle(PortStyle.protected.ink)
          } else if g.ahead + g.behind == 0 {
            Text("In sync").foregroundStyle(PortStyle.unlimited.ink)
          } else {
            if g.ahead > 0 && g.behind > 0 {
              Text("Diverged").foregroundStyle(PortStyle.protected.ink)
            }
            if g.ahead > 0 { Text("↑\(g.ahead) ahead").foregroundStyle(Color.brand) }
            if g.behind > 0 { Text("↓\(g.behind) behind").foregroundStyle(PortStyle.lease.ink) }
          }
        }
      }.lineLimit(1).help("Compared with local tracking refs at the last refresh")
      if let remote = g.remote, remote.web == nil {
        Text(remote.destination).lineLimit(1).truncationMode(.middle).textSelection(.enabled)
          .foregroundStyle(Color.detail).help(remote.destination)
      }
    }
  }

  private func commitRow(_ commit: GitCommit) -> some View {
    VStack(alignment: .leading, spacing: 2) {
      Text(commit.subject).font(Panel.detail).lineLimit(inspector ? 2 : 1).help(commit.subject)
      HStack(spacing: 6) {
        Text(commit.hash).monospaced().foregroundStyle(Color.brand).textSelection(.enabled)
        Text(commit.author).lineLimit(1)
        if historyOpen {
          Spacer()
          Text(commit.age(store.now)).fixedSize()
        }
      }.foregroundStyle(Color.detail).help(commit.date.formatted())
    }.padding(.leading, 15)
  }
}

private struct ChangeBar: View {
  let status: GitStatus
  var body: some View {
    let parts = [
      ("staged", status.staged, PortStyle.unlimited.ink),
      ("modified", status.modified, PortStyle.protected.ink),
      ("untracked", status.untracked, PortStyle.lease.ink),
      ("conflicted", status.conflicts, PortStyle.danger.ink)
    ].filter { $0.1 > 0 }
    let total = max(1, parts.reduce(0) { $0 + $1.1 })
    VStack(alignment: .leading, spacing: 5) {
      GeometryReader { geometry in
        HStack(spacing: 0) {
          ForEach(parts, id: \.0) { part in
            part.2.frame(width: geometry.size.width * CGFloat(part.1) / CGFloat(total))
          }
        }.clipShape(Capsule())
      }.frame(height: 4).accessibilityHidden(true)
      LazyVGrid(columns: [GridItem(.adaptive(minimum: 87), spacing: 4, alignment: .leading)], alignment: .leading, spacing: 3) {
        ForEach(parts, id: \.0) { part in
          Text("\(part.1) \(part.0)").foregroundStyle(part.2)
        }
      }
    }.help("A file can have both staged and unstaged changes. The bar counts both.")
  }
}

private struct LineCounts: View {
  let lines: GitLines
  var body: some View {
    HStack(spacing: 5) {
      Text("+\(lines.added)").foregroundStyle(PortStyle.unlimited.ink)
      Text("−\(lines.removed)").foregroundStyle(PortStyle.danger.ink)
    }.fixedSize().monospacedDigit()
  }
}

private struct GitFileRow: View {
  private static let editor = NSWorkspace.shared.urlForApplication(withBundleIdentifier: "com.microsoft.VSCode")
  let change: GitChange
  let root: String
  let now: Date
  @State private var unavailable = false

  var body: some View {
    let editor = Self.editor
    let info = change.path + (change.sizeBytes.map { " · " + fileSizeLabel($0) } ?? "") + (change.modifiedAt.map {
      "\nModified " + Date(timeIntervalSince1970: $0).formatted()
    } ?? "")
    Group {
      if let editor, change.openable {
        Button {
          guard let file = change.file(in: root) else { unavailable = true; return }
          NSWorkspace.shared.open([file], withApplicationAt: editor, configuration: .init()) { _, error in
            if error != nil { DispatchQueue.main.async { unavailable = true } }
          }
        } label: { fileLabel }
          .buttonStyle(.plain).help("Open in VS Code · \(info)")
      } else {
        fileLabel.help(info)
      }
    }.alert("Could not open this file", isPresented: $unavailable) { Button("OK") {} }
  }

  private var fileLabel: some View {
    HStack(spacing: 5) {
      Text(change.code).font(Panel.control.monospaced()).frame(width: 20)
        .foregroundStyle(change.code == "!" ? PortStyle.danger.ink : Color.brand)
      Text(change.path).font(Panel.caption.monospaced()).lineLimit(1).truncationMode(.middle)
      Spacer(minLength: 0)
      if let stamp = change.modifiedAt {
        Text(Date(timeIntervalSince1970: stamp).age(at: now)).foregroundStyle(Color.detail).fixedSize()
      }
      if let lines = change.lines { LineCounts(lines: lines) }
    }.frame(minHeight: 22).contentShape(Rectangle())
  }
}
