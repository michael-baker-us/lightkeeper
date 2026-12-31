import SwiftUI

enum Panel {
  static let title = Font.system(size: 14, weight: .semibold)
  static let heading = Font.body.weight(.semibold)
  static let port = Font.system(.body, design: .monospaced, weight: .semibold)
  static let detail = Font.callout
  static let caption = Font.system(size: 11)
  static let control = caption.weight(.medium)
  static let icon = Font.system(size: 12, weight: .medium)
  static let chevron = Font.system(size: 9, weight: .semibold)

  static let controlHeight: CGFloat = 22
  static let target: CGFloat = 26
  static let fieldWidth: CGFloat = 72
  static let badgeWidth: CGFloat = 88
  static let row: CGFloat = 40
  static let shape = RoundedRectangle(cornerRadius: 6)
  static let surface = Color.primary.opacity(0.06)
  static let selected = Color.adaptive(light: 0xFFFFFF, dark: 0x45454D)
}

extension View {
  // Draw a compact face inside the larger clickable label.
  func panelControl(width: CGFloat? = nil, fill: Color = Panel.surface) -> some View {
    font(Panel.control).lineLimit(1)
      .padding(.horizontal, width == nil ? 8 : 0)
      .frame(width: width, height: Panel.controlHeight)
      .background(fill, in: Panel.shape)
      .frame(minWidth: Panel.target, minHeight: Panel.target)
      .contentShape(Rectangle())
  }

  func panelIcon() -> some View {
    font(Panel.icon).frame(width: Panel.target, height: Panel.target).contentShape(Rectangle())
  }

  func segment(selected: Bool, tint: Color = .brand) -> some View {
    font(Panel.control).lineLimit(1)
      .foregroundStyle(selected ? tint : Color.detail)
      .frame(height: Panel.controlHeight - 4)
      .background {
        if selected {
          RoundedRectangle(cornerRadius: 4)
            .fill(Panel.selected)
            .shadow(color: .black.opacity(0.14), radius: 1, y: 1)
        }
      }
      .frame(height: Panel.target).contentShape(Rectangle())
  }

  func segmentTrack() -> some View {
    padding(.horizontal, 2)
      .background { Panel.shape.fill(Panel.surface).frame(height: Panel.controlHeight) }
  }
}

struct PanelButtonStyle: ButtonStyle {
  @Environment(\.isEnabled) private var enabled
  var primary = false

  func makeBody(configuration: Configuration) -> some View {
    configuration.label
      .foregroundStyle(primary ? Color.white : Color.primary)
      .panelControl(fill: primary ? Color.action : Panel.surface)
      .opacity(enabled ? (configuration.isPressed ? 0.7 : 1) : 0.45)
  }
}
