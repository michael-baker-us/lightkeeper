import SwiftUI

// The menu bar tints template images for its background and selection state.
// Cache the three vector drawings so new scans only change which one we use.
enum PortsideMark {
  static let anchor = draw()
  static let dueSoon = draw(badge: .dot)
  static let unavailable = draw(badge: .warning)

  private enum Badge { case dot, warning }

  private static func draw(badge: Badge? = nil) -> NSImage {
    let image = NSImage(size: NSSize(width: 18, height: 18), flipped: true) { _ in
      guard let context = NSGraphicsContext.current?.cgContext else { return false }
      context.setStrokeColor(CGColor(gray: 0, alpha: 1))
      context.setFillColor(CGColor(gray: 0, alpha: 1))
      context.setLineWidth(1.75)
      context.setLineCap(.round)

      // Eye, shank and crossbar.
      context.strokeEllipse(in: CGRect(x: 6.8, y: 1.25, width: 4.4, height: 4.4))
      context.move(to: CGPoint(x: 9, y: 5.65))
      context.addLine(to: CGPoint(x: 9, y: 16.6))
      context.move(to: CGPoint(x: 5.8, y: 8.5))
      context.addLine(to: CGPoint(x: 12.2, y: 8.5))
      context.strokePath()

      // Two connection points at the tips of the anchor.
      context.move(to: CGPoint(x: 2.5, y: 11.25))
      context.addCurve(to: CGPoint(x: 15.5, y: 11.25),
        control1: CGPoint(x: 3.4, y: 17.4), control2: CGPoint(x: 14.6, y: 17.4))
      context.strokePath()
      for x in [2.5, 15.5] {
        context.fillEllipse(in: CGRect(x: x - 1.85, y: 9.4, width: 3.7, height: 3.7))
      }

      switch badge {
      case .dot:
        context.fillEllipse(in: CGRect(x: 13.75, y: 1.5, width: 4, height: 4))
      case .warning:
        context.move(to: CGPoint(x: 16, y: 1.25))
        context.addLine(to: CGPoint(x: 16, y: 4.4))
        context.strokePath()
        context.fillEllipse(in: CGRect(x: 15, y: 6, width: 2, height: 2))
      case nil: break
      }
      return true
    }
    image.isTemplate = true
    return image
  }
}

struct MenuBarLabel: View {
  let image: NSImage
  let count: Int?
  let warning: String

  var body: some View {
    HStack(spacing: 3) {
      Image(nsImage: image).renderingMode(.template)
      Text(count.map(String.init) ?? "–").monospacedDigit()
    }
    .accessibilityElement(children: .ignore)
    .accessibilityLabel(count.map { "Portside, \($0) visible port" + ($0 == 1 ? "" : "s") }
      ?? "Portside, port count unavailable")
    .accessibilityValue(warning)
  }
}
