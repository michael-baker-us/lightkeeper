import SwiftUI

struct FileList: View {
  @EnvironmentObject private var store: Store
  @ObservedObject var library: FileLibrary
  @Binding var query: String
  @Binding var showingView: Bool
  let compact: Bool
  @State private var collapsed = Set<String>()
  @State private var filter = Filter.all

  private enum Filter: String, CaseIterable {
    case all = "All", detected = "Detected", added = "Added"
    func includes(_ file: DeveloperFile) -> Bool {
      self == .all || file.added == (self == .added)
    }
  }

  private var demo: Bool { store.snapshot?.source == "demo" }
  private var controlsDisabled: Bool { library.busy || library.choosing || demo }

  var body: some View {
    let matches = library.items.filter { $0.matches(query) }
    let visible = matches.filter(filter.includes)
    let groups = store.fileDisplay.sections(visible)
    VStack(spacing: 0) {
      if compact && showingView {
        options(groups).padding(.horizontal, 14).padding(.top, 2)
      }
      HStack(spacing: 1) {
        ForEach(Filter.allCases, id: \.self) { choice in
          let selected = filter == choice
          Button { filter = choice } label: {
            Text("\(choice.rawValue) \(matches.filter(choice.includes).count)")
              .font(Panel.control).monospacedDigit()
              .foregroundStyle(selected ? Color.brand : Color.detail)
              .padding(.horizontal, 5).frame(height: Panel.target)
              .overlay(alignment: .bottom) {
                if selected { Capsule().fill(Color.brand).frame(height: 2) }
              }.contentShape(Rectangle())
          }.buttonStyle(.plain).accessibilityAddTraits(selected ? .isSelected : [])
        }
        Spacer(minLength: 2)
        if !compact {
          ViewButton(showing: $showingView, section: .files).padding(.trailing, 10)
        }
        Button {
          library.choose {
            query = ""
            filter = .all
            collapsed.removeAll()
          }
        } label: {
          Label("Add files…", systemImage: "plus").font(Panel.control)
            .frame(height: Panel.target).contentShape(Rectangle())
        }.buttonStyle(.plain).foregroundStyle(Color.brand)
          .disabled(controlsDisabled).help("Add one or more files, including hidden files")
        Button { library.load() } label: {
          Image(systemName: "arrow.clockwise").panelIcon().foregroundStyle(Color.detail)
        }.buttonStyle(.plain).keyboardShortcut("r").disabled(controlsDisabled)
          .help("Refresh files (⌘R)").accessibilityLabel("Refresh files")
      }.lineLimit(1).padding(.leading, 10).padding(.trailing, 8)
        .padding(.top, compact ? (showingView ? 3 : 5) : 4).padding(.bottom, compact ? 0 : 4)
      if !compact && showingView {
        options(groups).frame(maxWidth: .infinity, alignment: .trailing)
          .padding(.horizontal, 14).padding(.bottom, 3)
      }
      Divider()
      if let error = library.error {
        Text(error).font(Panel.detail).foregroundStyle(PortStyle.danger.ink)
          .fixedSize(horizontal: false, vertical: true).padding(10)
      }
      if visible.isEmpty {
        VStack(spacing: 4) {
          if library.busy {
            ProgressView().controlSize(.small)
          } else if !query.isEmpty {
            Text("No matching files").font(Panel.heading)
            Button("Clear search") { query = "" }.buttonStyle(.link)
          } else if library.error == nil {
            Text(filter == .added ? "No added files" : "No files found").font(Panel.heading)
            Text("Use Add files to keep shortcuts to your own files.")
              .foregroundStyle(Color.detail)
          }
        }.font(Panel.detail).frame(maxWidth: .infinity, maxHeight: compact ? nil : .infinity)
          .padding(.vertical, 24)
      } else {
        ScrollView {
          LazyVStack(spacing: 0) {
            ForEach(groups) { group in
              if store.fileDisplay.grouping != .none { header(group) }
              if !collapsed.contains(group.id) {
                ForEach(group.items) { file in
                  row(file)
                  if file.id != group.items.last?.id { Divider().padding(.horizontal, 12) }
                }
              }
            }
          }.padding(.vertical, 2)
        }.frame(height: compact ? listHeight(groups) : nil)
      }
    }.onAppear { if !demo { library.load() } }
      .onChange(of: store.fileDisplay.grouping) { collapsed.removeAll() }
      .onChange(of: query) { collapsed.removeAll() }
      .onChange(of: filter) { collapsed.removeAll() }
  }

  private func options(_ groups: [FileSection]) -> some View {
    GroupedViewOptions(column: $store.fileDisplay.column, ascending: $store.fileDisplay.ascending,
      grouping: $store.fileDisplay.grouping, collapsed: $collapsed,
      groupIDs: store.fileDisplay.grouping == .none ? [] : groups.map(\.id),
      help: "Group files by folder, tool or source")
  }

  private func listHeight(_ groups: [FileSection]) -> CGFloat {
    let headers = store.fileDisplay.grouping == .none ? 0 : CGFloat(groups.count) * Panel.target
    let rows = groups.reduce(0) { $0 + (collapsed.contains($1.id) ? 0 : $1.items.count) }
    let available = (NSScreen.main?.visibleFrame.height ?? 740) - 220
    return min(headers + CGFloat(rows) * (Panel.row + 1) + 4, max(160, min(500, available)))
  }

  private func header(_ group: FileSection) -> some View {
    let closed = collapsed.contains(group.id)
    let grouping = store.fileDisplay.grouping
    let title = grouping == .folder ? (group.id as NSString).abbreviatingWithTildeInPath : group.id
    return Button {
      if closed { collapsed.remove(group.id) } else { collapsed.insert(group.id) }
    } label: {
      HStack(spacing: 6) {
        Image(systemName: closed ? "chevron.right" : "chevron.down")
          .font(Panel.chevron).frame(width: 10)
        Image(systemName: grouping.symbol).font(Panel.icon)
        Text(verbatim: title).truncationMode(.middle).help(group.id)
        Spacer(minLength: 0)
        let count = group.items.count
        Text("\(count) file\(count == 1 ? "" : "s")").monospacedDigit().foregroundStyle(Color.detail)
      }.font(Panel.control).lineLimit(1).foregroundStyle(Color.brand)
        .padding(.horizontal, 13).frame(height: Panel.target).contentShape(Rectangle())
    }.buttonStyle(.plain).background(Color.brand.opacity(0.065))
      .accessibilityElement(children: .combine).accessibilityHint(closed ? "Expand group" : "Collapse group")
  }

  private func row(_ file: DeveloperFile) -> some View {
    let editLabel = "Edit in " + (FileLibrary.editors.first?.name ?? "text editor")
    return HStack(spacing: 5) {
      Button { library.edit(file) } label: {
        HStack(spacing: 9) {
          Image(systemName: file.available ? (file.added ? "doc.badge.plus" : "doc.text") : "exclamationmark.triangle")
            .foregroundStyle(file.available ? (file.added ? PortStyle.unlimited.ink : Color.brand) : PortStyle.protected.ink)
            .frame(width: 18).accessibilityHidden(true)
          VStack(alignment: .leading, spacing: 1) {
            HStack(spacing: 6) {
              Text(verbatim: file.name).font(Panel.heading).truncationMode(.middle)
              Text(file.available ? file.source : "Unavailable").font(Panel.control)
                .foregroundStyle(file.available ? (file.added ? PortStyle.unlimited.ink : Color.detail) : PortStyle.protected.ink)
                .fixedSize()
            }
            Text(verbatim: file.location).font(Panel.caption).foregroundStyle(Color.detail)
              .truncationMode(.middle)
          }.frame(maxWidth: .infinity, alignment: .leading)
          if file.available {
            Label(editLabel, systemImage: "pencil")
              .labelStyle(.iconOnly).font(Panel.icon).foregroundStyle(Color.brand)
          }
        }.frame(height: Panel.row).contentShape(Rectangle())
      }.buttonStyle(FileButtonStyle()).disabled(!file.available || demo)
        .help(demo ? "Editing is disabled in the demo" : file.available ? "\(editLabel) · \(file.path)" : file.path)
      Menu { actions(file) } label: {
        Image(systemName: "ellipsis").panelIcon().foregroundStyle(Color.detail)
      }.menuStyle(.button).menuIndicator(.hidden).buttonStyle(.plain)
        .accessibilityLabel("Actions for \(file.name)").help("File actions")
    }.lineLimit(1).padding(.leading, 10).padding(.trailing, 3)
      .modifier(FileHover())
      .contextMenu { actions(file) }.padding(.horizontal, 4)
  }

  @ViewBuilder private func actions(_ file: DeveloperFile) -> some View {
    if file.available {
      ForEach(FileLibrary.editors, id: \.url) { editor in
        Button("Edit in \(editor.name)") { library.edit(file, using: editor.url) }.disabled(demo)
      }
      Divider()
      Button("Reveal in Finder") { NSWorkspace.shared.activateFileViewerSelecting([file.url]) }.disabled(demo)
    }
    Button("Copy path") {
      NSPasteboard.general.clearContents()
      NSPasteboard.general.setString(file.path, forType: .string)
    }
    if file.added {
      Divider()
      Button("Remove from list") { library.load(["remove", file.path]) }
        .disabled(controlsDisabled).help("Keeps the file on disk")
    }
  }
}

// Hovering a row should not sort and group the whole file list again.
private struct FileHover: ViewModifier {
  @State private var hovered = false

  func body(content: Content) -> some View {
    content.background(hovered ? Panel.surface : Color.clear, in: Panel.shape)
      .contentShape(Rectangle()).onHover { hovered = $0 }
  }
}

// Keep paths legible even when a missing file cannot be opened.
private struct FileButtonStyle: ButtonStyle {
  func makeBody(configuration: Configuration) -> some View {
    configuration.label.opacity(configuration.isPressed ? 0.65 : 1)
  }
}

struct FileFooter<Actions: View>: View {
  @ViewBuilder var actions: Actions
  var body: some View {
    HStack {
      Label("Only file paths are saved", systemImage: "lock")
      Spacer()
      actions
    }.font(Panel.caption).foregroundStyle(Color.detail)
      .padding(.horizontal, 12).frame(height: Panel.target + 4)
  }
}
