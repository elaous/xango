package br.example.hello

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Checkbox
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextField
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

@Composable
fun Hello(dispatch: (id: String, event: String, value: String) -> Unit = { _, _, _ -> }) {
    var field0 by remember { mutableStateOf("xango") }
    Column(modifier = Modifier.clip(RoundedCornerShape(12.dp)).background(Color(0xFFF3F4F6)).padding(16.dp)) {
        Text(text = "Hello, xango!", modifier = Modifier, style = MaterialTheme.typography.headlineLarge)
        Text(text = "Greeted 0 times.", modifier = Modifier, color = Color(0xFF6B7280), fontSize = 14.sp)
        Text(text = "Battery: ", modifier = Modifier, color = Color(0xFF6B7280), fontSize = 14.sp)
        TextField(value = field0, onValueChange = { field0 = it; dispatch("name", "input", it) }, modifier = Modifier)
        Button(onClick = { dispatch("greet", "click", "") }, colors = ButtonDefaults.buttonColors(containerColor = Color(0xFF1A56DB), contentColor = Color(0xFFFFFFFF)), shape = RoundedCornerShape(8.dp), contentPadding = PaddingValues(8.dp)) {
            Text(text = "Greet", fontWeight = FontWeight.Bold)
        }
    }
}
