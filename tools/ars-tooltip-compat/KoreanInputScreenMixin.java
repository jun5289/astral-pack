package dev.astral.compat;

import net.minecraft.class_437;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

@Mixin(targets = "com.hyfata.najoan.koreanpatch.client.EventListener", remap = false)
abstract class KoreanInputScreenMixin {
    @Inject(method = "hasTextField", at = @At("HEAD"), cancellable = true)
    private static void astral$recognizeSpellBook(class_437 screen, CallbackInfoReturnable<Boolean> callback) {
        if (screen.getClass().getName().equals("com.hollingsworth.arsnouveau.client.gui.book.GuiSpellBook")) {
            callback.setReturnValue(true);
        }
    }
}
