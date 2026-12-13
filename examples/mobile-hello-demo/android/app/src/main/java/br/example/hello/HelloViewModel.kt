package br.example.hello

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope

class HelloViewModel : ViewModel() {
    val model = XangoModel(Bridges.create(), viewModelScope)

    override fun onCleared() {
        model.close()
    }
}
