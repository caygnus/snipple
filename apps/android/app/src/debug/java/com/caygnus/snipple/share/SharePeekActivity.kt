package com.caygnus.snipple.share

import android.app.Activity
import android.content.Intent
import android.os.Bundle
import com.caygnus.snipple.log.Logger

class SharePeekActivity : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        Logger.d(TAG) { describe(intent) }
        finish()
    }

    private fun describe(intent: Intent): String = buildString {
        appendLine("action=${intent.action}")
        appendLine("type=${intent.type}")
        appendLine("EXTRA_TEXT=${intent.getCharSequenceExtra(Intent.EXTRA_TEXT)}")
        appendLine("EXTRA_SUBJECT=${intent.getStringExtra(Intent.EXTRA_SUBJECT)}")
        appendLine("clipData.itemCount=${intent.clipData?.itemCount}")
        append("extras=${intent.extras?.keySet()?.sorted()}")
    }

    private companion object {
        const val TAG = "S2Probe"
    }
}
