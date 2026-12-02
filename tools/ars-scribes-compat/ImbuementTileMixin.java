package dev.astral.scribescompat;

import net.minecraft.class_1799;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Pseudo;
import org.spongepowered.asm.mixin.Shadow;

@Pseudo
@Mixin(targets = "com.hollingsworth.arsnouveau.common.block.tile.ImbuementTile", remap = false)
abstract class ImbuementTileMixin {
    @Shadow public abstract class_1799 method_59984(int slot);
    @Shadow public abstract boolean method_59987();

    // Kilt remapped the shared methods to RecipeInput rather than Container.
    public class_1799 method_5438(int slot) {
        return method_59984(slot);
    }

    public boolean method_5442() {
        return method_59987();
    }
}

