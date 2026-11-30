package dev.astral.economycompat.mixin;

import dev.astral.economycompat.CoreResultBound;

import com.google.gson.JsonElement;
import com.google.gson.JsonObject;
import dev.ssteam.economy.Model;
import java.util.HashSet;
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

    @Inject(method = "parse", at = @At("HEAD"), cancellable = true)
    private void astral$quarantineUnpricedOutputs(
            String recipeId, String recipeType, JsonObject recipe,
            class_1860<?> nativeRecipe, CallbackInfo callback) {
        JsonElement serializer = recipe.get("type");
        if (serializer == null || !serializer.isJsonPrimitive()) {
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
