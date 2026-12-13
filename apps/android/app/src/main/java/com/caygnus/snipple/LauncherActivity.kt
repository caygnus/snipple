package com.caygnus.snipple

import android.app.Activity
import android.content.Intent
import android.os.Bundle

class LauncherActivity : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (isTaskRoot) startActivity(Intent(intent).setClass(this, MainActivity::class.java))
        finish()
    }
}
