package com.caygnus.snipple.item.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.caygnus.snipple.R
import com.caygnus.snipple.item.Structured
import com.caygnus.snipple.ui.theme.SnippleTheme
import com.caygnus.snipple.ui.theme.SnippleTypography

@Composable
fun StructuredView(structured: Structured, modifier: Modifier = Modifier) {
    val colors = SnippleTheme.colors
    Column(modifier, verticalArrangement = Arrangement.spacedBy(20.dp)) {
        structured.recipe?.let { recipe ->
            if (recipe.ingredients.isNotEmpty()) {
                ItemSection(R.string.item_ingredients) { Lines(recipe.ingredients.map { "• $it" }) }
            }
            if (recipe.steps.isNotEmpty()) {
                ItemSection(R.string.item_steps) { Lines(recipe.steps.mapIndexed { index, step -> "${index + 1}. $step" }) }
            }
        }
        if (structured.places.isNotEmpty()) {
            ItemSection(R.string.item_places) {
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    structured.places.forEach { place ->
                        Column {
                            Text(place.name, style = SnippleTypography.label, color = colors.textPrimary)
                            val where = listOfNotNull(place.address, place.city, place.country).joinToString(", ")
                            if (where.isNotEmpty()) Text(where, style = SnippleTypography.caption, color = colors.textSecondary)
                        }
                    }
                }
            }
        }
        if (structured.products.isNotEmpty()) {
            ItemSection(R.string.item_products) {
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    structured.products.forEach { product ->
                        Column {
                            Text(product.name, style = SnippleTypography.label, color = colors.textPrimary)
                            val detail = listOfNotNull(product.brand, product.price, product.url).joinToString(" · ")
                            if (detail.isNotEmpty()) Text(detail, style = SnippleTypography.caption, color = colors.textSecondary)
                        }
                    }
                }
            }
        }
        if (structured.tools.isNotEmpty()) {
            ItemSection(R.string.item_tools) {
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    structured.tools.forEach { tool ->
                        Column {
                            Text(tool.name, style = SnippleTypography.label, color = colors.textPrimary)
                            tool.url?.let { Text(it, style = SnippleTypography.caption, color = colors.textSecondary) }
                        }
                    }
                }
            }
        }
    }
}

@Composable
internal fun Lines(lines: List<String>, modifier: Modifier = Modifier) {
    Column(modifier, verticalArrangement = Arrangement.spacedBy(6.dp)) {
        lines.forEach { Text(it, style = SnippleTypography.body, color = SnippleTheme.colors.textPrimary) }
    }
}
