package com.caygnus.snipple.imports

import android.content.ContentResolver
import android.net.Uri
import okhttp3.MediaType
import okhttp3.RequestBody
import okio.BufferedSink
import okio.source
import java.io.FileNotFoundException

class ContentBody(
    private val resolver: ContentResolver,
    private val uri: Uri,
    private val size: Long?,
) : RequestBody() {
    override fun contentType(): MediaType? = null

    override fun contentLength(): Long = size ?: -1

    override fun writeTo(sink: BufferedSink) {
        val input = resolver.openInputStream(uri) ?: throw FileNotFoundException("no stream for the chosen file")
        input.source().use { sink.writeAll(it) }
    }
}
