import SwiftUI

// A sibling of the row button, so pinning never opens a file or selects a row.
// Reserve the same space for the resting icon and the hover action.
struct RowPin: ViewModifier {
  let pinned: Bool
  let name: String
  var enabled = true
  var eligible = true
  var inset: CGFloat = 7
  var symbol: String?
  var tint = Color.detail
  let toggle: () -> Void
  @State private var hovered = false

  func body(content: Content) -> some View {
    content.overlay(alignment: .leading) {
      Group {
        if pinned || (hovered && eligible) {
          Button(action: toggle) {
            Image(systemName: pinned ? "pin.fill" : "pin").panelIcon()
              .foregroundStyle(Color.brand)
          }.buttonStyle(.plain).focusable(false).disabled(!enabled)
            .help(pinned ? "Unpin" : "Pin")
            .accessibilityLabel((pinned ? "Unpin " : "Pin ") + name)
        } else if let symbol {
          Image(systemName: symbol).panelIcon().foregroundStyle(tint)
            .allowsHitTesting(false).accessibilityHidden(true)
        }
      }.padding(.leading, inset)
    }
    .onHover { hovered = $0 }
  }
}

struct PortRowPin: ViewModifier {
  @EnvironmentObject private var store: Store
  let row: Listener?
  var inset: CGFloat = 7

  @ViewBuilder func body(content: Content) -> some View {
    if let row {
      content.modifier(RowPin(pinned: row.pinned, name: "port \(row.port)",
        enabled: !store.loadingPortPins, eligible: row.canPin, inset: inset) {
          store.togglePin(row)
        })
    } else {
      content
    }
  }
}
