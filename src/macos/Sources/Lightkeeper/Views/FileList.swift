import SwiftUI

enum FileFilter: String, CaseIterable {
  case all = "All", configs = "Configs", ai = "AI Tools", detected = "Detected", added = "Added", pinned = "Pinned"
  func includes(_ file: DeveloperFile) -> Bool {
    switch self {
    case .all: return true
    case .configs: return file.kind == nil
    case .ai: return file.kind != nil
    case .detected: return !file.added
    case .added: return file.added
    case .pinned: return file.isPinned
    }
  }

  var hint: String {
    switch self {
    case .all: return "All files"
    case .configs: return "Developer files outside AI Tools"
    case .ai: return "AI instructions, settings, rules and skills"
    case .detected: return "Automatically detected files"
    case .added: return "Shortcuts you added"
    case .pinned: return "Pinned files"
    }
  }
}

struct FileList: View {
  @EnvironmentObject private var store: Store
  @ObservedObject var library: FileLibrary
  @Binding var query: String
  @Binding var showingView: Bool
  let compact: Bool
  private var scope: GroupExpansion.Scope { .files(store.fileDisplay.grouping) }
  @Binding var filter: FileFilter
  @State var creating: FileTemplate?
  @State private var newName = ""

  private var demo: Bool { store.snapshot?.source == "demo" }
  private var controlsDisabled: Bool { library.busy || library.choosing || demo }

  var body: some View {
    let text = query.trimmingCharacters(in: .whitespacesAndNewlines)
    let matches = library.items.filter { $0.matches(text) }
    let visible = matches.filter(filter.includes)
    let groups = store.fileDisplay.sections(visible)
    VStack(spacing: 0) {
      ListToolbar(scope: .files(filter, query), compact: compact, showingView: $showingView) {
        FilterButtons(choices: FileFilter.allCases, selection: $filter) { choice in
          matches.filter(choice.includes).count
        } hint: { $0.hint }
      } actions: {
        addMenu
        Button { library.load() } label: {
          Image(systemName: "arrow.clockwise").panelIcon().foregroundStyle(Color.detail)
        }.buttonStyle(.plain).keyboardShortcut("r").disabled(controlsDisabled)
          .help("Refresh files (⌘R)").accessibilityLabel("Refresh files")
      } options: {
        options(groups)
      }
      if let creating { creationForm(creating) }
      if let error = library.error {
        Text(error).font(Panel.detail).foregroundStyle(PortStyle.danger.ink)
          .fixedSize(horizontal: false, vertical: true).padding(10)
      }
      if visible.isEmpty && creating != nil {
        if !compact { Spacer(minLength: 0) }
      } else if visible.isEmpty {
        VStack(spacing: 4) {
          if library.busy {
            ProgressView().controlSize(.small)
          } else if !query.isEmpty {
            Text("No matching files").font(Panel.heading)
          } else if filter == .pinned {
            Text("No pinned files").font(Panel.heading)
            Text("Hover over a file and click the pin.").foregroundStyle(Color.detail)
          } else if filter == .ai && library.error == nil {
            Text("No AI tool files found").font(Panel.heading)
            Text("Use + to create instructions, rules, settings or a skill.")
              .foregroundStyle(Color.detail)
          } else if library.error == nil {
            Text(filter == .added ? "No added files" : "No files found").font(Panel.heading)
            Text("Use + to add shortcuts to your own files.")
              .foregroundStyle(Color.detail)
          }
          if !library.busy && (!query.isEmpty || filter != .all) {
            Button("Clear filters") { query = ""; filter = .all }.buttonStyle(.link).font(Panel.control)
          }
        }.font(Panel.detail).frame(maxWidth: .infinity, maxHeight: compact ? nil : .infinity)
          .padding(.vertical, 24)
      } else {
        ScrollView {
          LazyVStack(spacing: 0) {
            ForEach(groups) { group in
              if store.fileDisplay.grouping != .none { header(group) }
              if store.groupExpansion[scope, group.id] {
                ForEach(group.items) { file in
                  row(file)
                  if file.id != group.items.last?.id { Divider().padding(.horizontal, 12) }
                }
              }
            }
          }
        }.frame(height: compact ? listHeight(groups) : nil)
      }
    }.onAppear { if !demo { library.load() } }
      .onChange(of: query) {
        if !query.isEmpty { store.groupExpansion.reveal(scope, ids: groups.map(\.id)) }
      }
      .onChange(of: filter) {
        if filter != .all { store.groupExpansion.reveal(scope, ids: groups.map(\.id)) }
      }
  }

  private var addMenu: some View {
    Menu {
      Button("Add existing files…") {
        library.choose { selected in
          query = ""
          filter = .all
          store.groupExpansion.reveal(scope, ids: selected.map(store.fileDisplay.grouping.key))
        }
      }
      if !library.templates.isEmpty {
        Section("Create for AI Tools") {
          ForEach(Set(library.templates.map(\.tool)).sorted(), id: \.self) { tool in
            Menu(tool) {
              ForEach(library.templates.filter { $0.tool == tool }) { template in
                Button(template.label) {
                  library.error = nil
                  newName = ""
                  creating = template
                }
              }
            }
          }
        }
      }
    } label: {
      ViewThatFits(in: .horizontal) {
        Label("Add", systemImage: "plus").font(Panel.control).fixedSize()
        Image(systemName: "plus").panelIcon()
      }.frame(height: Panel.target).contentShape(Rectangle())
    }.menuStyle(.button).menuIndicator(.hidden).buttonStyle(.plain).foregroundStyle(Color.brand)
      .accessibilityLabel("Add files").disabled(controlsDisabled).help("Add existing files or create AI tool files")
  }

  private func creationForm(_ template: FileTemplate) -> some View {
    let path = template.destination(newName)
    let valid = template.accepts(newName)
    return VStack(alignment: .leading, spacing: 6) {
      HStack {
        Text(template.id == "shared-skill" ? "New shared skill" : "\(template.tool) · \(template.kind)").font(Panel.heading)
        Spacer()
        Button("Cancel") { creating = nil; library.error = nil }.buttonStyle(PanelButtonStyle())
        Button("Create & open") {
          let args = ["create", template.id] + (template.named ? [newName] : [])
          library.load(args) { files in
            creating = nil
            query = ""
            filter = .ai
            if let file = files.first(where: { $0.path == path }) {
              store.groupExpansion.reveal(scope, ids: [store.fileDisplay.grouping.key(file)])
            }
          }
        }.buttonStyle(PanelButtonStyle(primary: true)).disabled(!valid)
      }
      if template.named {
        TextField("Name, e.g. code-review", text: $newName)
          .textFieldStyle(.roundedBorder).controlSize(.small)
      }
      if valid || newName.isEmpty {
        Text(verbatim: (path as NSString).abbreviatingWithTildeInPath)
          .monospaced().textSelection(.enabled).foregroundStyle(Color.detail)
      } else {
        Text("Use up to 64 lowercase letters, digits and single hyphens.").foregroundStyle(PortStyle.danger.ink)
      }
    }.disabled(controlsDisabled).font(Panel.detail).padding(10)
      .frame(maxWidth: .infinity, alignment: .leading).background(Color.brand.opacity(0.055))
  }

  private func options(_ groups: [FileSection]) -> some View {
    GroupedViewOptions(column: $store.fileDisplay.activeColumn, sortOptions: store.fileDisplay.sortOptions,
      ascending: $store.fileDisplay.ascending,
      grouping: $store.fileDisplay.grouping, scope: scope,
      groupIDs: store.fileDisplay.grouping == .none ? [] : groups.map(\.id),
      help: "Group files by folder, tool or source")
  }

  private func listHeight(_ groups: [FileSection]) -> CGFloat {
    let headers = store.fileDisplay.grouping == .none ? 0 : CGFloat(groups.count) * Panel.target
    let rows = groups.reduce(CGFloat.zero) { height, group in
      guard store.groupExpansion[scope, group.id] else { return height }
      return height + CGFloat(group.items.count) * (Panel.row + 2) + CGFloat(max(0, group.items.count - 1))
    }
    let available = (NSScreen.main?.visibleFrame.height ?? 740) - 220 - (creating == nil ? 0 : 100)
    return min(headers + rows, max(160, min(500, available)))
  }

  private func header(_ group: FileSection) -> some View {
    let closed = !store.groupExpansion[scope, group.id]
    let grouping = store.fileDisplay.grouping
    let title = grouping == .folder ? (group.id as NSString).abbreviatingWithTildeInPath : group.id
    return Button {
      store.groupExpansion[scope, group.id].toggle()
    } label: {
      GroupHeaderLabel(title: title, symbol: grouping.symbol, open: !closed, hasPins: group.hasPins) {
        let count = group.items.count
        Text("\(count) file\(count == 1 ? "" : "s")").foregroundStyle(Color.detail)
      }.help(group.id)
    }.buttonStyle(.plain).background(Color.brand.opacity(0.065))
      .accessibilityElement(children: .combine).accessibilityHint(closed ? "Expand group" : "Collapse group")
  }

  private func row(_ file: DeveloperFile) -> some View {
    let editLabel = "Edit in " + (FileLibrary.editors.first?.name ?? "text editor")
    let modified = file.modifiedDate
    let bytes = file.sizeBytes.map { "\n\($0.formatted()) bytes" } ?? ""
    let info = file.path + bytes + (modified.map { "\nModified " + $0.formatted() } ?? "")
    return HStack(spacing: 5) {
      Button { library.edit(file) } label: {
        HStack(spacing: 9) {
          Color.clear.frame(width: 18, height: 18).accessibilityHidden(true)
          VStack(alignment: .leading, spacing: 1) {
            HStack(spacing: 6) {
              Text(verbatim: file.name).font(Panel.heading).truncationMode(.middle)
              Text(file.available ? (file.kind ?? file.source) : "Unavailable").font(Panel.control)
                .foregroundStyle(file.available ? (file.added ? PortStyle.unlimited.ink : Color.detail) : PortStyle.protected.ink)
                .fixedSize()
            }
            Text(verbatim: file.location).truncationMode(.middle)
              .font(Panel.caption).foregroundStyle(Color.detail)
          }.frame(maxWidth: .infinity, alignment: .leading)
          VStack(alignment: .trailing, spacing: 1) {
            if let size = file.sizeBytes { Text(fileSizeLabel(size)).font(Panel.control) }
            if let modified {
              Text(modified.age(at: store.now))
                .accessibilityLabel("Modified \(modified.formatted())")
            }
          }.font(Panel.caption).foregroundStyle(Color.detail).monospacedDigit().fixedSize()
          if file.available {
            Label(editLabel, systemImage: "pencil")
              .labelStyle(.iconOnly).font(Panel.icon).foregroundStyle(Color.brand)
          }
        }.frame(height: Panel.row + 2).contentShape(Rectangle())
      }.buttonStyle(FileButtonStyle()).disabled(!file.available || demo)
        .help(demo ? "Editing is disabled in the demo" : file.available ? "\(editLabel) · \(info)" : info)
      Menu { actions(file) } label: {
        Image(systemName: "ellipsis").panelIcon().foregroundStyle(Color.detail)
      }.menuStyle(.button).menuIndicator(.hidden).buttonStyle(.plain)
        .accessibilityLabel("Actions for \(file.name)").help("File actions")
    }.lineLimit(1).padding(.leading, 10).padding(.trailing, 3)
      .modifier(RowPin(pinned: file.isPinned, name: file.name, enabled: !library.busy, inset: 6,
        symbol: file.symbol,
        tint: file.available ? (file.added ? PortStyle.unlimited.ink : Color.brand) : PortStyle.protected.ink) {
          togglePin(file)
        })
      .modifier(FileHover())
      .contextMenu { actions(file) }.padding(.horizontal, 4)
  }

  private func togglePin(_ file: DeveloperFile) {
    if demo {
      if let index = library.items.firstIndex(where: { $0.path == file.path }) {
        library.items[index].pinned = !file.isPinned
      }
    } else {
      library.load([file.isPinned ? "unpin" : "pin", file.path])
    }
  }

  @ViewBuilder private func actions(_ file: DeveloperFile) -> some View {
    Button(file.isPinned ? "Unpin" : "Pin") { togglePin(file) }.disabled(library.busy)
    Divider()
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
