package com.caygnus.snipple.ui

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import com.caygnus.snipple.log.Logger

object Clipboard {
    fun copy(context: Context, label: String, text: String): Boolean =
        try {
            (context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager).setPrimaryClip(ClipData.newPlainText(label, text))
            true
        } catch (refused: RuntimeException) {
            Logger.w(refused, tag = "Clipboard") { "clipboard refused" }
            false
        }
}
