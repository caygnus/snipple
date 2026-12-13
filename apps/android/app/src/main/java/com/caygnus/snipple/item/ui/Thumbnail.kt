package com.caygnus.snipple.item.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.blur
import androidx.compose.ui.draw.clip
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.unit.dp
import coil3.compose.AsyncImage
import com.caygnus.snipple.R
import com.caygnus.snipple.item.Thumb
import com.caygnus.snipple.ui.theme.SnippleTheme

private val ThumbShape = RoundedCornerShape(8.dp)
private const val BLUR_DP = 24

@Composable
fun Thumbnail(thumb: Thumb, modifier: Modifier = Modifier) {
    val colors = SnippleTheme.colors
    Box(
        modifier.clip(ThumbShape).background(colors.surfaceRaised).border(1.dp, colors.line, ThumbShape),
        contentAlignment = Alignment.Center,
    ) {
        Icon(painterResource(R.drawable.ic_platform_generic), contentDescription = null, tint = colors.textSecondary, modifier = Modifier.size(24.dp))
        when (thumb) {
            Thumb.None, Thumb.Hidden -> Unit
            is Thumb.Plain -> Photo(thumb.url, Modifier)
            is Thumb.Blurred -> Photo(thumb.url, Modifier.blur(BLUR_DP.dp))
        }
    }
}

@Composable
private fun BoxScope.Photo(url: String, modifier: Modifier) {
    AsyncImage(model = url, contentDescription = null, contentScale = ContentScale.Crop, modifier = modifier.matchParentSize())
}
