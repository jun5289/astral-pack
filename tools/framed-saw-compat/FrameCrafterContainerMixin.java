package dev.astral.framedsaw.mixin;

import net.minecraft.class_1277;
import net.minecraft.class_1799;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Pseudo;

/**
 * FramedBlocks Fabric (Unofficial) 1.1.3: FramingSawMenu$FrameCrafterContainer extends
 * SimpleContainer and implements RecipeInput, but the intermediary bridge for
 * RecipeInput.getItem(int) (method_59984) is missing, so placing an item in the
 * Framing Saw throws AbstractMethodError. Add the bridge, delegating to
 * SimpleContainer.getItem(int) (method_5438).
 */
@Pseudo
@Mixin(targets = "xfacthd.framedblocks.common.menu.FramingSawMenu$FrameCrafterContainer", remap = false)
public abstract class FrameCrafterContainerMixin {
    public class_1799 method_59984(int slot) {
        return ((class_1277) (Object) this).method_5438(slot);
    }
}
