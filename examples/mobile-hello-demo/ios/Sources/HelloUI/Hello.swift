import SwiftUI

struct Hello: View {
    var dispatch: (_ id: String, _ event: String, _ value: String) -> Void = { _, _, _ in }
    @State private var field0 = "xango"

    var body: some View {
        VStack(alignment: .leading) {
            Text("Hello, xango!")
                .font(.largeTitle)
            Text("Greeted 0 times.")
                .font(.system(size: 14))
                .foregroundColor(Color(red: 0.420, green: 0.447, blue: 0.502))
            Text("Battery: ")
                .font(.system(size: 14))
                .foregroundColor(Color(red: 0.420, green: 0.447, blue: 0.502))
            TextField("", text: $field0)
                .onChange(of: field0) { _, new in dispatch("name", "input", new) }
            Button("Greet") { dispatch("greet", "click", "") }
                .bold()
                .foregroundColor(Color(red: 1.000, green: 1.000, blue: 1.000))
                .padding(8)
                .background(Color(red: 0.102, green: 0.337, blue: 0.859))
                .cornerRadius(8)
        }
        .padding(16)
        .background(Color(red: 0.953, green: 0.957, blue: 0.965))
        .cornerRadius(12)
    }
}
