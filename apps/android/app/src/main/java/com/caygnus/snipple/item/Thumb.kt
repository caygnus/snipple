package com.caygnus.snipple.item

sealed interface Thumb {
    data object None : Thumb
    data class Plain(val url: String) : Thumb
    data class Blurred(val url: String) : Thumb
    data object Hidden : Thumb

    companion object {
        const val BLUR_MIN_SDK = 31

        fun of(card: ItemCard, revealed: Boolean, sdkInt: Int): Thumb {
            val url = card.thumbnailUrl ?: return None
            return when {
                !card.sensitive || revealed -> Plain(url)
                sdkInt >= BLUR_MIN_SDK -> Blurred(url)
                else -> Hidden
            }
        }
    }
}
