package com.caygnus.snipple.auth

import android.content.Context
import android.os.Build
import androidx.credentials.CredentialManager
import androidx.credentials.CustomCredential
import androidx.credentials.GetCredentialRequest
import androidx.credentials.exceptions.GetCredentialCancellationException
import androidx.credentials.exceptions.NoCredentialException
import com.google.android.libraries.identity.googleid.GetGoogleIdOption
import com.google.android.libraries.identity.googleid.GetSignInWithGoogleOption
import com.google.android.libraries.identity.googleid.GoogleIdTokenCredential

class GoogleIdToken(val token: String, val rawNonce: String)

object GoogleSignIn {
    fun options(serverClientId: String, rawNonce: String): GetGoogleIdOption =
        GetGoogleIdOption.Builder()
            .setServerClientId(serverClientId)
            .setFilterByAuthorizedAccounts(false)
            .setNonce(Nonce.sha256Hex(rawNonce))
            .build()

    suspend fun request(context: Context, serverClientId: String): GoogleIdToken? {
        val rawNonce = Nonce.random()
        val manager = CredentialManager.create(context)
        val accountsRequest = GetCredentialRequest.Builder().addCredentialOption(options(serverClientId, rawNonce)).build()
        val systemCredentialManager = Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE &&
            context.getSystemService(Context.CREDENTIAL_SERVICE) != null
        val request = if (systemCredentialManager) {
            val prepared = manager.prepareGetCredential(accountsRequest)
            if (!prepared.hasCredentialResults(GoogleIdTokenCredential.TYPE_GOOGLE_ID_TOKEN_CREDENTIAL)) {
                throw NoCredentialException("No Google account on this phone")
            }
            val picker = GetSignInWithGoogleOption.Builder(serverClientId).setNonce(Nonce.sha256Hex(rawNonce)).build()
            GetCredentialRequest.Builder().addCredentialOption(picker).build()
        } else {
            accountsRequest
        }
        val credential = try {
            manager.getCredential(context, request).credential
        } catch (cancelled: GetCredentialCancellationException) {
            return null
        }
        check(credential is CustomCredential && credential.type == GoogleIdTokenCredential.TYPE_GOOGLE_ID_TOKEN_CREDENTIAL) {
            "Google returned an unexpected credential"
        }
        return GoogleIdToken(GoogleIdTokenCredential.createFrom(credential.data).idToken, rawNonce)
    }
}
