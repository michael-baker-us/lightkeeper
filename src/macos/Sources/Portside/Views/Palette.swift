import SwiftUI

extension Color {
  static func adaptive(light: UInt32, dark: UInt32) -> Color {
    func rgb(_ hex: UInt32) -> NSColor {
      NSColor(
        srgbRed: CGFloat(hex >> 16) / 255, green: CGFloat(hex >> 8 & 255) / 255,
        blue: CGFloat(hex & 255) / 255, alpha: 1)
    }
    let day = rgb(light)
    let night = rgb(dark)
    return Color(nsColor: NSColor(name: nil) { appearance in
      appearance.bestMatch(from: [.darkAqua, .aqua]) == .darkAqua ? night : day
    })
  }

  static let brand = adaptive(light: 0x4934BD, dark: 0xBDB3FF)
  static let action = Color(red: 0.35, green: 0.25, blue: 0.78)
  static let detail = adaptive(light: 0x505867, dark: 0xB7BECF)
}

// Opaque backgrounds keep badge contrast independent of row selection and vibrancy.
struct PortStyle {
  let ink: Color
  let fill: Color

  static let unlimited = PortStyle(
    ink: .adaptive(light: 0x006449, dark: 0x76EBC2),
    fill: .adaptive(light: 0xDAF6EA, dark: 0x123D34))
  static let lease = PortStyle(
    ink: .adaptive(light: 0x005799, dark: 0x80D6FF),
    fill: .adaptive(light: 0xDFEFFF, dark: 0x153653))
  static let curfew = PortStyle(
    ink: .adaptive(light: 0x6C28A6, dark: 0xD9B3FF),
    fill: .adaptive(light: 0xF1E5FF, dark: 0x402655))
  static let protected = PortStyle(
    ink: .adaptive(light: 0x854900, dark: 0xFFD083),
    fill: .adaptive(light: 0xFFF0CD, dark: 0x483418))
  static let danger = PortStyle(
    ink: .adaptive(light: 0xB01837, dark: 0xFF99A9),
    fill: .adaptive(light: 0xFFE4E8, dark: 0x512432))
}

extension Mode {
  var style: PortStyle {
    switch self {
    case .none: return .unlimited
    case .lease: return .lease
    case .curfew: return .curfew
    }
  }
}

extension Target {
  var portStyle: PortStyle { protectedReason == nil ? schedule.mode.style : .protected }
}

struct SelectionMark: View {
  var body: some View {
    Capsule().fill(Color.brand).frame(width: 3, height: 24)
      .accessibilityHidden(true)
  }
}
