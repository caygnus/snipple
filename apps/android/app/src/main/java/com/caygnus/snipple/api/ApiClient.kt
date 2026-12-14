package com.caygnus.snipple.api

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import kotlinx.serialization.KSerializer
import kotlinx.serialization.Serializable
import kotlinx.serialization.serializer
import okhttp3.HttpUrl
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response

@Serializable
private data class ApiErrorBody(val code: String? = null, val message: String? = null)

class ApiClient(
    http: Lazy<OkHttpClient>,
    private val baseUrl: suspend () -> HttpUrl,
    private val token: suspend () -> String?,
    private val refresh: suspend () -> String?,
) {
    private val http by http

    suspend inline fun <reified O> get(path: String, query: List<Pair<String, String>> = emptyList()): O =
        send(path, { target -> url(withQuery(target, query)).get() }) { decode(it, serializer<O>()) }

    suspend inline fun <reified I, reified O> post(path: String, body: I): O =
        send(path, { target -> url(target).post(jsonBody(body, serializer<I>())) }) { decode(it, serializer<O>()) }

    suspend inline fun <reified I, reified O> patch(path: String, body: I): O =
        send(path, { target -> url(target).patch(jsonBody(body, serializer<I>())) }) { decode(it, serializer<O>()) }

    suspend inline fun <reified O> deleteReturning(path: String): O =
        send(path, { target -> url(target).delete() }) { decode(it, serializer<O>()) }

    suspend fun delete(path: String, query: List<Pair<String, String>> = emptyList()) =
        send(path, { target -> url(withQuery(target, query)).delete() }) { }

    suspend fun <T> send(path: String, build: Request.Builder.(HttpUrl) -> Unit, read: (Response) -> T): T {
        require(path.startsWith("/v1/")) { "API paths start with /v1/" }
        return withContext(Dispatchers.IO) {
            val target = checkNotNull(baseUrl().resolve(path)) { "invalid API path" }
            var response = execute(target, token(), build)
            if (response.code == 401) {
                val renewed = refresh()
                if (renewed != null) {
                    response.close()
                    response = execute(target, renewed, build)
                }
            }
            response.use { if (it.isSuccessful) read(it) else throw errorOf(it) }
        }
    }

    private fun execute(target: HttpUrl, bearer: String?, build: Request.Builder.(HttpUrl) -> Unit): Response {
        val request = Request.Builder().apply {
            build(target)
            if (bearer != null) header("Authorization", "Bearer $bearer")
        }.build()
        return http.newCall(request).execute()
    }

    private fun errorOf(response: Response): ApiError {
        val body = runCatching { ApiJson.decodeFromString<ApiErrorBody>(response.body?.string().orEmpty()) }.getOrNull()
        return ApiError(response.code, body?.code, body?.message?.takeIf { it.isNotBlank() } ?: "Request failed with status ${response.code}")
    }

    @PublishedApi
    internal fun withQuery(target: HttpUrl, query: List<Pair<String, String>>): HttpUrl =
        target.newBuilder().apply { query.forEach { (name, value) -> addQueryParameter(name, value) } }.build()

    @PublishedApi
    internal fun <I> jsonBody(body: I, serializer: KSerializer<I>): RequestBody =
        ApiJson.encodeToString(serializer, body).toRequestBody(JSON)

    @PublishedApi
    internal fun <O> decode(response: Response, serializer: KSerializer<O>): O {
        val text = response.body?.string().orEmpty()
        return ApiJson.decodeFromString(serializer, text.ifBlank { "{}" })
    }

    private companion object {
        val JSON = "application/json".toMediaType()
    }
}
