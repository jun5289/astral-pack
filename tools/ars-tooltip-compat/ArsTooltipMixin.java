package dev.astral.compat;

import java.util.List;
import com.mojang.datafixers.util.Either;
import net.minecraft.class_1799;
import net.minecraft.class_327;
import net.minecraft.class_332;
import net.minecraft.class_5348;
import net.minecraft.class_5632;
import net.minecraft.class_5684;
import net.minecraft.class_8000;
import net.minecraft.class_8001;
import net.neoforged.neoforge.client.ClientHooks;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.gen.Invoker;
import xyz.bluspring.kilt.injections.client.gui.GuiGraphicsInjection;

@Mixin(value = class_332.class, remap = false)
public abstract class ArsTooltipMixin {
    @Invoker("method_51435")
    protected abstract void astral$drawTooltip(class_327 font, List<class_5684> components, int x, int y, class_8000 positioner);

    public void renderComponentTooltipFromElements(
        class_327 font, List<Either<class_5348, class_5632>> elements, int x, int y, class_1799 stack
    ) {
        class_332 graphics = (class_332) (Object) this;
        GuiGraphicsInjection kilt = (GuiGraphicsInjection) graphics;
        class_1799 previous = kilt.kilt$getTooltipStack();
        kilt.kilt$setTooltipStack(stack);
        try {
            var tooltips = ClientHooks.gatherTooltipComponentsFromElements(
                stack, elements, x, graphics.method_51421(), graphics.method_51443(), font
            );
            astral$drawTooltip(font, tooltips, x, y, class_8001.field_41687);
        } finally {
            kilt.kilt$setTooltipStack(previous);
        }
    }
}
