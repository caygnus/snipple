package com.caygnus.snipple.item

import com.caygnus.snipple.link.WebLink

data class LinkRow(val title: String?, val description: String?, val url: String?)

enum class QuoteKind { QUOTING, REPLYING_TO }

data class QuoteBlock(val kind: QuoteKind, val handle: String?, val text: String?, val url: String?)

object SourceBlocks {
    fun meta(item: Item): String? =
        listOfNotNull(item.subtype, item.community, item.siteName).filter(String::isNotEmpty).joinToString(" · ").ifEmpty { null }

    fun card(item: Item): LinkRow? = item.card?.let { LinkRow(it.title, it.description, it.url.takeIf(WebLink::isWeb)) }

    fun quotes(item: Item): List<QuoteBlock> = listOfNotNull(
        item.quote?.let { block(QuoteKind.QUOTING, it) },
        item.inReplyTo?.let { block(QuoteKind.REPLYING_TO, it) },
    )

    private fun block(kind: QuoteKind, ref: PostRef) = QuoteBlock(kind, ref.author?.handle, ref.text ?: ref.title, ref.url.takeIf(WebLink::isWeb))
}
