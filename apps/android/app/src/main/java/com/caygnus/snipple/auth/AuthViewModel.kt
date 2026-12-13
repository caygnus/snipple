package com.caygnus.snipple.auth

import android.content.Context
import android.content.Intent
import androidx.annotation.StringRes
import androidx.credentials.exceptions.NoCredentialException
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.caygnus.snipple.BuildConfig
import com.caygnus.snipple.R
import com.caygnus.snipple.log.Logger
import com.caygnus.snipple.server.ServerConfig
import com.caygnus.snipple.server.ServerConnection
import com.caygnus.snipple.server.ServerUrl
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class SignInState(
    val serverFailed: Boolean = false,
    val working: Boolean = false,
    val linkSentTo: String? = null,
    @StringRes val problem: Int? = null,
)

data class ServerState(val working: Boolean = false, val failed: Boolean = false)

class AuthViewModel(private val auth: AuthRepository, private val connection: ServerConnection) : ViewModel() {
    private val _state = MutableStateFlow(SignInState())
    val state: StateFlow<SignInState> = _state.asStateFlow()

    private val _server = MutableStateFlow(ServerState())
    val server: StateFlow<ServerState> = _server.asStateFlow()

    val config: StateFlow<ServerConfig?> = connection.config

    val phase: StateFlow<AuthPhase> = auth.phase

    init {
        connectToSaved()
    }

    fun connectToSaved() {
        viewModelScope.launch {
            _state.update { it.copy(serverFailed = false) }
            connection.restored()
            if (connection.config.value != null) return@launch
            try {
                connection.connect(connection.savedUrl() ?: BuildConfig.DEFAULT_SERVER_URL)
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "default server did not answer" }
                _state.update { it.copy(serverFailed = true) }
            }
        }
    }

    suspend fun savedUrl(): String = connection.savedUrl().orEmpty()

    fun connectTo(url: String, done: () -> Unit) {
        viewModelScope.launch {
            _server.value = ServerState(working = true)
            try {
                val target = requireNotNull(ServerUrl.normalize(url, allowHttp = BuildConfig.DEBUG)) { "not a server address" }
                if (target != connection.savedUrl() && phase.value == AuthPhase.SignedIn) auth.signOut()
                connection.connect(target)
                _server.value = ServerState()
                done()
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "server did not answer" }
                _server.value = ServerState(failed = true)
            }
        }
    }

    fun signInWithGoogle(context: Context) {
        launchSignIn(R.string.sign_in_google_failed) {
            val token = GoogleSignIn.request(context, BuildConfig.GOOGLE_WEB_CLIENT_ID) ?: return@launchSignIn
            auth.signInWithGoogle(token)
        }
    }

    fun sendMagicLink(email: String) {
        val address = email.trim()
        launchSignIn(R.string.sign_in_email_failed) {
            require("@" in address) { "not an email address" }
            auth.sendMagicLink(address)
            _state.update { it.copy(linkSentTo = address) }
        }
    }

    fun linkReturned(intent: Intent) {
        launchSignIn(R.string.sign_in_link_other_device) { auth.linkReturned(intent) }
    }

    fun useAnotherEmail() {
        _state.update { it.copy(linkSentTo = null, problem = null) }
    }

    private fun launchSignIn(@StringRes failure: Int, block: suspend () -> Unit) {
        viewModelScope.launch {
            _state.update { it.copy(working = true, problem = null) }
            val problem = try {
                block()
                null
            } catch (cancelled: CancellationException) {
                throw cancelled
            } catch (none: NoCredentialException) {
                R.string.sign_in_google_none
            } catch (failed: Exception) {
                Logger.w(failed, tag = TAG) { "sign-in failed" }
                failure
            }
            _state.update { it.copy(working = false, problem = problem) }
        }
    }

    private companion object {
        const val TAG = "Auth"
    }
}
