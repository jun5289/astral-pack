package dev.astral.compat;

import com.hollingsworth.nuggets.client.gui.CopyEditBox;
import net.minecraft.class_2561;
import net.minecraft.class_437;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Pseudo;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

@Pseudo
@Mixin(targets = "com.hollingsworth.arsnouveau.client.gui.book.GuiSpellBook", remap = false)
abstract class ArsSpellBookInputMixin extends class_437 {
    protected ArsSpellBookInputMixin(class_2561 title) {
        super(title);
    }

    @Inject(method = "method_25400", at = @At("HEAD"), cancellable = true)
    private void astral$typeInFocusedField(char character, int modifiers, CallbackInfoReturnable<Boolean> callback) {
        if (this.method_25399() instanceof CopyEditBox field && field.method_25400(character, modifiers)) {
            callback.setReturnValue(true);
        }
    }

    @Inject(method = "method_25404", at = @At("HEAD"), cancellable = true)
    private void astral$editFocusedField(int key, int scanCode, int modifiers, CallbackInfoReturnable<Boolean> callback) {
        if (this.method_25399() instanceof CopyEditBox field && field.method_25404(key, scanCode, modifiers)) {
            callback.setReturnValue(true);
        }
    }
}
