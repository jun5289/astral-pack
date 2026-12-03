package dev.astral.economycompat.mixin;

import dev.astral.economycompat.CoreResultBound;

import com.google.gson.JsonElement;
import com.google.gson.JsonPrimitive;
import com.google.gson.JsonObject;
import dev.ssteam.economy.Model;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import net.minecraft.class_1860;
import org.spongepowered.asm.mixin.Final;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Shadow;
import org.spongepowered.asm.mixin.gen.Invoker;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

@Mixin(targets = "dev.ssteam.economy.NativeGraph", remap = false)
abstract class NativeGraphMixin {
    @Shadow @Final private Model m;

    @Invoker("output")
    abstract Map<String, Long> astral$output(JsonElement value);

    @Invoker("ingredient")
    abstract Model.Slot astral$ingredient(JsonElement value);

    @Inject(method = "parse", at = @At("HEAD"), cancellable = true)
    private void astral$quarantineUnpricedOutputs(
            String recipeId, String recipeType, JsonObject recipe,
            class_1860<?> nativeRecipe, CallbackInfo callback) {
        JsonElement serializer = recipe.get("type");
        if (serializer == null || !serializer.isJsonPrimitive()) {
            return;
        }

        if (astral$recordDimensionRecipe(recipeId, serializer.getAsString(), recipe)) {
            callback.cancel();
            return;
        }
        Set<String> outputs = new HashSet<>();
        switch (serializer.getAsString()) {
            case "fdbosses:weapon_core" -> {
                if (!(nativeRecipe instanceof CoreResultBound)) {
                    return;
                }
                m.coverage.merge("astral_nonproducing_transform", 1, Integer::sum);
                callback.cancel();
                return;
            }
            case "ars_nouveau:scry_ritual" -> {
                // Scrying highlights blocks without producing an item.
                m.coverage.merge("astral_nonproducing_transform", 1, Integer::sum);
                callback.cancel();
                return;
            }
            case "ars_nouveau:enchantment", "ars_nouveau:reactive_enchantment" ->
                    outputs.add("minecraft:enchanted_book");
            case "ars_nouveau:armor_upgrade", "ars_nouveau:prestidigitation", "ars_nouveau:spell_write" -> {
                // These apparatus recipes replace the catalyst with a copy carrying new components.
                m.coverage.merge("astral_nonproducing_transform", 1, Integer::sum);
                callback.cancel();
                return;
            }
            case "ars_nouveau:caster_tome" -> outputs.add("ars_nouveau:caster_tome");
            case "ars_nouveau:budding_conversion" -> {
                if (!"minecraft:budding_amethyst".equals(astral$string(recipe, "result"))) {
                    return;
                }
                outputs.addAll(Set.of("minecraft:budding_amethyst", "minecraft:amethyst_shard",
                        "minecraft:small_amethyst_bud", "minecraft:medium_amethyst_bud",
                        "minecraft:large_amethyst_bud", "minecraft:amethyst_cluster"));
            }
            case "ars_nouveau:glyph" -> {
                if (!astral$readOutput(recipe.get("output"), outputs)) {
                    return;
                }
            }
            case "ars_nouveau:crush" -> {
                JsonElement entries = recipe.get("output");
                if (entries == null || !entries.isJsonArray()) {
                    return;
                }
                for (JsonElement entry : entries.getAsJsonArray()) {
                    if (!entry.isJsonObject()
                            || !astral$readOutput(entry.getAsJsonObject().get("stack"), outputs)) {
                        return;
                    }
                }
            }
            default -> {
                return;
            }
        }

        if (outputs.isEmpty()) {
            return;
        }
        for (String item : outputs) {
            m.quarantine.putIfAbsent(item, "Unpriced Ars Nouveau output: " + recipeId);
        }
        m.coverage.merge("astral_quarantined_ars_outputs", 1, Integer::sum);
        callback.cancel();
    }

    private boolean astral$recordDimensionRecipe(String id, String serializer, JsonObject recipe) {
        switch (serializer) {
            case "ars_additions:imbue_scroll" -> m.edge(id,
                    List.of(astral$slot(new JsonPrimitive("ars_nouveau:spell_parchment"), 1)),
                    Map.of("ars_additions:imbued_spell_parchment", 1L), serializer);
            case "ars_additions:bulk_scribing" -> {
                // Blank parchment changes item type; the other targets retain their item identity.
                m.edge(id, List.of(astral$slot(new JsonPrimitive("ars_nouveau:blank_parchment"), 1)),
                        Map.of("ars_nouveau:spell_parchment", 1L), serializer);
            }
            case "ars_additions:charm_charging", "ars_elemental:netherite_upgrade" ->
                m.coverage.merge("astral_nonproducing_transform", 1, Integer::sum);
            case "ars_additions:locate_structure" ->
                m.coverage.merge("astral_structure_lookup", 1, Integer::sum);
            case "ars_elemental:head_cut" -> {
                // Beheading is a mob-drop path, with no priced consumed item.
                for (String item : astral$checkedOutput(recipe.get("output"), id).keySet()) {
                    m.quarantine.putIfAbsent(item, "Unpriced beheading drop: " + id);
                }
            }
            case "ars_additions:source_spawner" -> {
                // This serializer configures the spawned entity, not an inventory output.
                // Keep the existing loot policies for the entity and leave the mob rules intact.
                m.coverage.merge("astral_entity_spawn_rule", 1, Integer::sum);
            }
            case "eternal_starlight:accessory_combination" -> {
                // Copies one equipment item and attaches the consumed accessory as a component.
                m.coverage.merge("astral_nonproducing_transform", 1, Integer::sum);
            }
            case "deeperdarker:crafting_special_sculktransmitterdye" -> {
                // Each dye can create a different registered transmitter from any existing transmitter.
                var transmitters = astral$slot(new JsonPrimitive("#deeperdarker:sculk_transmitters"), 1);
                for (String transmitter : transmitters.choices()) {
                    m.edge(id + "/" + transmitter, List.of(transmitters), Map.of(transmitter, 1L), serializer);
                }
            }
            case "eternal_starlight:alloy" -> {
                var inputs = new ArrayList<Model.Slot>();
                for (JsonElement ingredient : recipe.getAsJsonArray("ingredients")) {
                    inputs.add(astral$slot(ingredient, 1));
                }
                // Bound every random byproduct at its maximum and omit fuel to avoid overstating cost.
                var outputs = new HashMap<String, Long>();
                for (JsonElement result : recipe.getAsJsonArray("results")) {
                    JsonObject entry = result.getAsJsonObject();
                    JsonElement provider = entry.get("amount");
                    long amount;
                    if (provider.isJsonPrimitive()) {
                        amount = provider.getAsLong();
                    } else {
                        var range = provider.getAsJsonObject();
                        if (!"minecraft:uniform".equals(astral$string(range, "type"))) {
                            throw new IllegalArgumentException("Unsupported alloy count provider: " + id);
                        }
                        amount = range.get("max_inclusive").getAsLong();
                    }
                    if (amount > 0) {
                        var stack = entry.getAsJsonObject("item").deepCopy();
                        stack.addProperty("count", amount);
                        astral$checkedOutput(stack, id).forEach((item, count) -> outputs.merge(item, count, Math::addExact));
                    }
                }
                if (inputs.isEmpty() || outputs.isEmpty()) {
                    throw new IllegalArgumentException("Missing alloy inputs or outputs: " + id);
                }
                m.edge(id, inputs, outputs, serializer);
            }
            case "eternal_starlight:ether_conversion" -> {
                var input = astral$slot(recipe.get("input"), 1);
                int index = 0;
                for (JsonElement result : recipe.getAsJsonArray("outputs")) {
                    // Outcomes are alternatives rather than joint byproducts.
                    m.edge(id + "/" + index++, List.of(input),
                            astral$checkedOutput(result.getAsJsonObject().get("output"), id), serializer);
                }
                if (index == 0) {
                    throw new IllegalArgumentException("Missing ether conversion outcomes: " + id);
                }
            }
            case "eternal_starlight:drying", "eternal_starlight:geyser_smoking",
                 "eternal_starlight:tool_modification" -> {
                long count = recipe.has("input_count") ? recipe.get("input_count").getAsLong() : 1;
                m.edge(id, List.of(astral$slot(recipe.get("input"), count)),
                        astral$checkedOutput(recipe.get("output"), id), serializer);
            }
            case "the_bumblezone:potion_candle_recipe" -> {
                m.quarantine.putIfAbsent("the_bumblezone:potion_candle", "Component-dependent candle: " + id);
                m.quarantine.putIfAbsent("minecraft:glass_bottle", "Possible returned potion container: " + id);
            }
            default -> {
                return false;
            }
        }
        m.coverage.merge(serializer, 1, Integer::sum);
        return true;
    }

    private Model.Slot astral$slot(JsonElement ingredient, long count) {
        if (ingredient != null && ingredient.isJsonPrimitive()) {
            String id = ingredient.getAsString();
            var object = new JsonObject();
            object.addProperty(id.startsWith("#") ? "tag" : "item", id.startsWith("#") ? id.substring(1) : id);
            ingredient = object;
        }
        var slot = astral$ingredient(ingredient);
        if (slot == null || slot.choices().isEmpty() || count < 1) {
            throw new IllegalArgumentException("Missing recipe ingredient: " + ingredient);
        }
        return new Model.Slot(slot.choices(), Math.multiplyExact(slot.count(), count));
    }

    private Map<String, Long> astral$checkedOutput(JsonElement stack, String id) {
        var outputs = astral$output(stack);
        if (outputs.isEmpty() || outputs.containsKey("minecraft:air")) {
            throw new IllegalArgumentException("Missing known recipe output: " + id);
        }
        return outputs;
    }

    private static String astral$string(JsonObject recipe, String key) {
        JsonElement value = recipe.get(key);
        return value != null && value.isJsonPrimitive() ? value.getAsString() : "";
    }

    private boolean astral$readOutput(JsonElement value, Set<String> outputs) {
        if (value == null || !value.isJsonObject()) {
            return false;
        }
        Map<String, Long> resolved = astral$output(value);
        if (resolved.isEmpty() || resolved.containsKey("minecraft:air")) {
            return false;
        }
        outputs.addAll(resolved.keySet());
        return true;
    }
}
