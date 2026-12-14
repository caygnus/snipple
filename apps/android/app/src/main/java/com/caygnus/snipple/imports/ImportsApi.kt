package com.caygnus.snipple.imports

import androidx.annotation.StringRes
import com.caygnus.snipple.R
import com.caygnus.snipple.api.ApiClient
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.serializer
import okhttp3.MultipartBody
import okhttp3.RequestBody

@Serializable
data class Import(
    val id: String,
    val platform: String,
    val format: String,
    val filename: String,
    val status: String,
    val total: Long = 0,
    val searchable: Long = 0,
    val waiting: Long = 0,
    val failed: Long = 0,
    val error: String? = null,
    @SerialName("created_at") val createdAt: String? = null,
    @SerialName("finished_at") val finishedAt: String? = null,
) {
    val finished: Boolean get() = status == "done" || status == "failed"

    val fraction: Float get() = if (total == 0L) 0f else searchable.toFloat() / total

    @get:StringRes
    val line: Int? get() = when {
        status == "failed" -> null
        status == "done" && total == 0L -> R.string.import_done_nothing_new
        status == "done" -> R.string.import_done
        else -> R.string.import_progress
    }

    val lineArgs: Array<Any> get() = if (status == "done") arrayOf(searchable) else arrayOf(searchable, total, waiting, failed)
}

class ImportsApi(private val api: ApiClient) {
    suspend fun create(name: String, file: RequestBody): Import {
        val form = MultipartBody.Builder().setType(MultipartBody.FORM).addFormDataPart("file", name, file).build()
        return api.send("/v1/imports", { target -> url(target).post(form) }) { api.decode(it, serializer<Import>()) }
    }

    suspend fun list(): List<Import> = api.get<List<Import>?>("/v1/imports").orEmpty()

    suspend fun get(id: String): Import = api.get("/v1/imports/$id")
}
