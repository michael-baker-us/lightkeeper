import SwiftUI

// The menu bar tints template images for its background and selection state.
// Cache the vector drawings so new scans only change which one we use.
enum LightkeeperMark {
  static let unlit = draw(lit: false)
  static let beacon = draw()
  static let dueSoon = draw(badge: .dot)
  static let unavailable = draw(badge: .warning)

  // Only the popover and Settings use the full-color app icon.
  static let app: NSImage = {
    let size = Panel.controlHeight
    // Trim the Finder icon's transparent margin so the tile fills its slot.
    let source = NSRect(origin: .zero, size: artwork.size)
    let inset = source.width * 100 / 1024
    return NSImage(size: NSSize(width: size, height: size), flipped: false) { rect in
      artwork.draw(in: rect, from: source.insetBy(dx: inset, dy: inset),
        operation: .sourceOver, fraction: 1)
      return true
    }
  }()

  private static let artwork: NSImage = {
    if let url = Bundle.main.url(forResource: "Lightkeeper", withExtension: "icns"),
      let image = NSImage(contentsOf: url) { return image }
    #if DEBUG
      // SwiftPM previews and tests run outside the app bundle.
      if let root = try? previewRepository(),
        let image = NSImage(contentsOf: root.appendingPathComponent("docs/images/lightkeeper.png")) {
        return image
      }
    #endif
    return NSImage(named: NSImage.applicationIconName) ?? unlit
  }()

  private enum Badge { case dot, warning }

  private static func draw(lit: Bool = true, badge: Badge? = nil) -> NSImage {
    let image = NSImage(size: NSSize(width: 18, height: 18), flipped: true) { _ in
      guard let context = NSGraphicsContext.current?.cgContext else { return false }
      context.setStrokeColor(CGColor(gray: 0, alpha: 1))
      context.setFillColor(CGColor(gray: 0, alpha: 1))
      context.setLineWidth(1.55)
      context.setLineCap(.round)
      context.setLineJoin(.round)

      // Solid silhouettes keep the lantern and its beams legible at 18 pt.
      func fill(_ points: [CGPoint]) {
        context.addLines(between: points)
        context.closePath()
        context.fillPath()
      }
      fill([CGPoint(x: 5, y: 4), CGPoint(x: 9, y: 0.65), CGPoint(x: 13, y: 4)])
      for x in [6.0, 10.5] {
        context.fill(CGRect(x: x, y: 3.5, width: 1.5, height: 4.4))
      }
      context.fill(CGRect(x: 4.5, y: 7.5, width: 9, height: 1.5))
      fill([CGPoint(x: 6.3, y: 8.5), CGPoint(x: 11.7, y: 8.5),
        CGPoint(x: 13.6, y: 17), CGPoint(x: 4.4, y: 17)])
      context.saveGState()
      context.setBlendMode(.clear)
      context.setLineWidth(1.6)
      context.setLineCap(.butt)
      context.move(to: CGPoint(x: 4, y: 14.7))
      context.addLine(to: CGPoint(x: 14, y: 10.1))
      context.strokePath()
      context.restoreGState()
      if !lit { return true }
      fill([CGPoint(x: 0.5, y: 3.8), CGPoint(x: 4.5, y: 5.2),
        CGPoint(x: 4.5, y: 6.3), CGPoint(x: 0.5, y: 7.7)])
      if badge == nil {
        fill([CGPoint(x: 17.5, y: 3.8), CGPoint(x: 13.5, y: 5.2),
          CGPoint(x: 13.5, y: 6.3), CGPoint(x: 17.5, y: 7.7)])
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
      if count != 0 {
        Text(count.map(String.init) ?? "–").monospacedDigit()
      }
    }
    .accessibilityElement(children: .ignore)
    .accessibilityLabel(accessibilityText)
    .accessibilityValue(warning)
  }

  private var accessibilityText: String {
    guard let count else { return "Lightkeeper, port count unavailable" }
    if count == 0 { return "Lightkeeper, no unprotected ports" }
    return "Lightkeeper, \(count) visible port" + (count == 1 ? "" : "s")
  }
}

extension MenuBarLabel {
  init(store: Store) {
    guard store.connected, let scan = store.snapshot, !scan.partial else {
      let count = store.portCount
      self.init(image: LightkeeperMark.unavailable, count: count == 0 ? nil : count,
        warning: store.connected ? "Partial scan" : "Offline")
      return
    }
    // Revealing protected ports in the list should not light an idle beacon.
    guard scan.targets.contains(where: { $0.protectedReason == nil && !$0.endpoints.isEmpty }) else {
      self.init(image: LightkeeperMark.unlit, count: 0, warning: "")
      return
    }
    let due = scan.targets.contains { $0.schedule.isDueSoon(scan.capturedAt) }
    self.init(image: due ? LightkeeperMark.dueSoon : LightkeeperMark.beacon,
      count: store.portCount, warning: due ? "Stop due soon" : "")
  }
}
