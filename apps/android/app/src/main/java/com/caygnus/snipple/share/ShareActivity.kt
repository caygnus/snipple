package com.caygnus.snipple.share

import android.content.Intent
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.viewModels
import androidx.core.net.toUri
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.caygnus.snipple.MainActivity
import com.caygnus.snipple.SnippleApplication
import com.caygnus.snipple.link.LinkTarget
import com.caygnus.snipple.share.ui.ShareSheet
import com.caygnus.snipple.ui.theme.SnippleTheme
import kotlinx.coroutines.launch

class ShareActivity : ComponentActivity() {
    private val services get() = (application as SnippleApplication).services

    private val viewModel: ShareViewModel by viewModels {
        viewModelFactory { initializer { ShareViewModel(services.shareSaver) } }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (savedInstanceState == null) {
            viewModel.share(if (intent.action == Intent.ACTION_SEND) intent.getCharSequenceExtra(Intent.EXTRA_TEXT)?.toString() else null)
        }
        setContent {
            SnippleTheme {
                ShareSheet(
                    state = viewModel.state.collectAsStateWithLifecycle().value,
                    billingEnabled = services.connection.config.collectAsStateWithLifecycle().value?.billingEnabled == true,
                    onOpen = { id -> openApp(LinkTarget.Item(id)) },
                    onUpgrade = { openApp(LinkTarget.Plan) },
                    onRetry = viewModel::retry,
                    onSignIn = { openApp(LinkTarget.Home) },
                    onChip = { chip -> lifecycleScope.launch { viewModel.chip(chip); finish() } },
                    onClose = ::finish,
                )
            }
        }
    }

    private fun openApp(target: LinkTarget) {
        val link = target.toLink()
        val launch = if (link == null) Intent(this, MainActivity::class.java) else Intent(Intent.ACTION_VIEW, link.toUri(), this, MainActivity::class.java)
        startActivity(launch)
        finish()
    }
}
