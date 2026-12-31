import SwiftUI

struct ProjectViewOptions: View {
  @EnvironmentObject var store: Store
  let groups: [ProjectSection]
  @Binding var collapsed: Set<String>

  var body: some View {
    GroupedViewOptions(column: $store.projectDisplay.column, ascending: $store.projectDisplay.ascending,
      grouping: $store.projectDisplay.grouping, collapsed: $collapsed,
      groupIDs: store.projectDisplay.grouping == .none ? [] : groups.map(\.id),
      help: "Group projects by folder, activity, branch or Git status")
  }
}

struct ProjectGroupHeader: View {
  @EnvironmentObject var store: Store
  let group: ProjectSection
  let grouping: ProjectGrouping
  let closed: Bool
  let toggle: () -> Void

  private var symbol: String {
    switch grouping {
    case .folder: return "folder"
    case .branch: return "arrow.triangle.branch"
    case .gitStatus: return GitGroup(rawValue: group.id)?.symbol ?? "circle"
    case .activity, .none: return "waveform.path.ecg"
    }
  }

  var body: some View {
    let folder = grouping == .folder && group.id != "/"
    let hidden = folder ? store.hiddenFolder(containing: group.id) : nil
    let path = hidden ?? group.id
    let action = hidden == nil ? "Hide folder" : "Unhide folder"
    let label = (path as NSString).abbreviatingWithTildeInPath
    let change = { store.setFolderHidden(path, hidden: hidden == nil) }
    HStack(spacing: 0) {
      Button(action: toggle) {
        HStack(spacing: 6) {
          Image(systemName: closed ? "chevron.right" : "chevron.down")
            .font(Panel.chevron).frame(width: 10)
          Image(systemName: hidden != nil ? "eye.slash" : symbol).font(Panel.icon)
          Text(group.title).truncationMode(.middle).help(group.id)
          Spacer(minLength: 0)
          let count = group.items.count
          let running = group.running
          if grouping != .activity && running > 0 {
            Text("\(running) running").foregroundStyle(PortStyle.unlimited.ink)
          }
          Text("\(count) project\(count == 1 ? "" : "s")").foregroundStyle(Color.detail)
        }.lineLimit(1).monospacedDigit().foregroundStyle(Color.brand)
          .padding(.leading, 13).padding(.trailing, folder ? 4 : 13)
          .frame(height: Panel.target).contentShape(Rectangle())
      }.buttonStyle(.plain).accessibilityElement(children: .combine)
        .accessibilityHint(closed ? "Expand group" : "Collapse group")
      if folder {
        if path == group.id {
          Button(action: change) {
            Image(systemName: hidden == nil ? "eye.slash" : "eye").panelIcon()
          }.buttonStyle(.plain).help("\(action) \(label) and its subfolders in Projects")
            .accessibilityLabel("\(action) \(label)").disabled(store.loadingProjects)
        } else {
          Menu {
            Button("\(action) \(label)", action: change)
          } label: {
            Image(systemName: "eye").panelIcon()
          }.menuStyle(.button).menuIndicator(.hidden).buttonStyle(.plain)
            .help("Hidden by \(label)").disabled(store.loadingProjects)
        }
      }
    }.font(Panel.control).foregroundStyle(Color.detail).padding(.trailing, folder ? 5 : 0)
      .background(Color.brand.opacity(0.065))
      .contextMenu {
        if folder {
          Button(path == group.id ? action : "\(action) \(label)", action: change)
            .disabled(store.loadingProjects)
        }
      }
  }
}
