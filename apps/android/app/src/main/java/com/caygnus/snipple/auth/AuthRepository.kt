package com.caygnus.snipple.auth

import android.content.Intent
import com.caygnus.snipple.analytics.Analytics
import com.caygnus.snipple.server.ServerConnection
import io.github.jan.supabase.auth.SignOutScope
import io.github.jan.supabase.auth.auth
import io.github.jan.supabase.auth.handleDeeplinks
import io.github.jan.supabase.auth.providers.Google
import io.github.jan.supabase.auth.providers.builtin.IDToken
import io.github.jan.supabase.auth.providers.builtin.OTP
import io.github.jan.supabase.auth.status.SessionStatus
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.emitAll
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn

enum class AuthPhase { Loading, SignedOut, SignedIn }

private fun phaseOf(status: SessionStatus) = when (status) {
    is SessionStatus.Initializing -> AuthPhase.Loading
    is SessionStatus.Authenticated, is SessionStatus.RefreshFailure -> AuthPhase.SignedIn
    is SessionStatus.NotAuthenticated -> AuthPhase.SignedOut
}

@OptIn(ExperimentalCoroutinesApi::class)
class AuthRepository(
    private val connection: ServerConnection,
    scope: CoroutineScope,
    private val beforeSignOut: suspend () -> Unit = {},
) {
    val phase: StateFlow<AuthPhase> = flow {
        connection.restored()
        emitAll(
            connection.config.flatMapLatest { config ->
                if (config == null) flowOf(SessionStatus.NotAuthenticated(isSignOut = false)) else connection.supabase().auth.sessionStatus
            },
        )
    }.map(::phaseOf).stateIn(scope, SharingStarted.Eagerly, AuthPhase.Loading)

    val signedIn: StateFlow<Boolean> = phase.map { it == AuthPhase.SignedIn }.stateIn(scope, SharingStarted.Eagerly, false)

    suspend fun signInWithGoogle(google: GoogleIdToken) {
        connection.supabase().auth.signInWith(IDToken) {
            idToken = google.token
            provider = Google
            nonce = google.rawNonce
        }
    }

    suspend fun sendMagicLink(email: String) {
        connection.supabase().auth.signInWith(OTP, redirectUrl = MAGIC_LINK_REDIRECT) {
            this.email = email
        }
    }

    suspend fun linkReturned(intent: Intent) {
        connection.restored()
        connection.supabase().handleDeeplinks(intent)
    }

    suspend fun accessToken(): String? {
        connection.restored()
        return if (connection.config.value == null) null else connection.supabase().auth.currentAccessTokenOrNull()
    }

    suspend fun refresh(): String? {
        connection.restored()
        if (connection.config.value == null) return null
        val auth = connection.supabase().auth
        return try {
            auth.refreshCurrentSession()
            auth.currentAccessTokenOrNull()
        } catch (failed: CancellationException) {
            throw failed
        } catch (failed: Exception) {
            null
        }
    }

    suspend fun signOut() {
        beforeSignOut()
        endSession(SignOutScope.GLOBAL)
    }

    suspend fun forgetLocally() {
        if (connection.config.value != null) endSession(SignOutScope.LOCAL)
        connection.forget()
    }

    private suspend fun endSession(scope: SignOutScope) {
        val auth = connection.supabase().auth
        Analytics.reset()
        try {
            auth.signOut(scope)
        } catch (failed: CancellationException) {
            throw failed
        } catch (failed: Exception) {
            auth.clearSession()
        }
    }

    private companion object {
        const val MAGIC_LINK_REDIRECT = "snipple://auth"
    }
}
