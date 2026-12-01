import SwiftUI

extension Color {
    init(hex: String) {
        let digits = hex.hasPrefix("#") ? String(hex.dropFirst()) : hex
        let value = UInt32(digits, radix: 16) ?? 0
        self.init(
            red: Double((value >> 16) & 0xFF) / 255,
            green: Double((value >> 8) & 0xFF) / 255,
            blue: Double(value & 0xFF) / 255
        )
    }
}

public struct XangoView: View {
    @ObservedObject private var model: XangoModel

    public init(model: XangoModel) {
        self.model = model
    }

    public var body: some View {
        VStack(alignment: .leading) {
            if let message = model.error {
                Text(message).foregroundColor(.red)
            }
            render(model.tree.root)
        }
    }

    private func styled(_ view: AnyView, _ style: XangoStyle?) -> AnyView {
        var result = view
        if let padding = style?.padding, padding > 0 {
            result = AnyView(result.padding(CGFloat(padding)))
        }
        if let background = style?.background {
            result = AnyView(result.background(Color(hex: background)))
        }
        if let radius = style?.radius, radius > 0 {
            result = AnyView(result.cornerRadius(CGFloat(radius)))
        }
        return result
    }

    private func font(_ level: Int?) -> Font {
        switch level ?? 0 {
        case 1: return .largeTitle
        case 2: return .title
        case 3: return .title2
        case 4: return .title3
        case 5: return .headline
        case 6: return .subheadline
        default: return .body
        }
    }

    private func render(_ node: XangoNode) -> AnyView {
        let kids = node.children ?? []
        switch node.kind {
        case "column":
            return styled(AnyView(VStack(alignment: .leading) {
                ForEach(Array(kids.enumerated()), id: \.offset) { _, child in render(child) }
            }), node.style)
        case "row":
            return styled(AnyView(HStack {
                ForEach(Array(kids.enumerated()), id: \.offset) { _, child in render(child) }
            }), node.style)
        case "text":
            var text = Text(node.text ?? "").font(node.style?.fontSize.map { Font.system(size: CGFloat($0)) } ?? font(node.level))
            if node.style?.bold == true { text = text.bold() }
            if let color = node.style?.color { text = text.foregroundColor(Color(hex: color)) }
            return styled(AnyView(text), node.style)
        case "button":
            var label = Text(node.text ?? "")
            if node.style?.bold == true { label = label.bold() }
            var button = AnyView(Button(action: { model.click(node) }) { label })
            if let color = node.style?.color { button = AnyView(button.foregroundColor(Color(hex: color))) }
            return styled(button, node.style)
        case "textfield":
            let binding = Binding(get: { model.fieldValue(node) }, set: { model.edit(node, $0) })
            return styled(AnyView(TextField("", text: binding).disabled(node.id == nil)), node.style)
        case "checkbox":
            let binding = Binding(get: { node.checked ?? false }, set: { model.toggle(node, $0) })
            return styled(AnyView(Toggle("", isOn: binding).labelsHidden()), node.style)
        default:
            return AnyView(EmptyView())
        }
    }
}
