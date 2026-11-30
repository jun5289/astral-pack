package dev.astral.compat;

import com.hyfata.najoan.koreanpatch.mixin.accessor.EditBoxAccessor;
import com.hyfata.najoan.koreanpatch.wrapper.WrapperEditBox;
import net.minecraft.class_310;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Pseudo;
import org.spongepowered.asm.mixin.Shadow;
import org.spongepowered.asm.mixin.Unique;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfoReturnable;

@Pseudo
@Mixin(targets = "com.hollingsworth.nuggets.client.gui.CopyEditBox", remap = false)
abstract class ArsCopyEditBoxMixin implements EditBoxAccessor {
    @Shadow public int displayPos;
    @Shadow public abstract String getValue();
    @Shadow public abstract int getCursorPosition();
    @Shadow public abstract void setHighlightPos(int position);
    @Shadow public abstract void insertText(String text);
    @Shadow public abstract boolean canConsumeInput();
    @Shadow public abstract String getHighlighted();

    @Unique private WrapperEditBox astral$koreanInput;

    @Unique
    private boolean astral$isFocusedSpellBookField() {
        var screen = class_310.method_1551().field_1755;
        return screen != null && screen.method_25399() == (Object)this
                && screen.getClass().getName().equals("com.hollingsworth.arsnouveau.client.gui.book.GuiSpellBook")
                && canConsumeInput();
    }

    @Unique
    private WrapperEditBox astral$koreanInput() {
        if (astral$koreanInput == null) {
            astral$koreanInput = new WrapperEditBox(this);
        }
        return astral$koreanInput;
    }

    @Inject(method = "method_25400", at = @At("HEAD"), cancellable = true)
    private void astral$typeHangul(char character, int modifiers, CallbackInfoReturnable<Boolean> callback) {
        if (astral$isFocusedSpellBookField()) {
            astral$koreanInput().charTyped(character, modifiers, callback, true);
        }
    }

    @Inject(method = "method_25404", at = @At("HEAD"), cancellable = true)
    private void astral$editHangul(int key, int scanCode, int modifiers, CallbackInfoReturnable<Boolean> callback) {
        if (astral$isFocusedSpellBookField()) {
            astral$koreanInput().keyPressed(key, callback);
        }
    }

    @Override public int getDisplayPos() { return displayPos; }
    @Override public String invokeGetValue() { return getValue(); }
    @Override public int invokeGetCursorPosition() { return getCursorPosition(); }
    @Override public void invokeSetHighlightPos(int position) { setHighlightPos(position); }
    @Override public void invokeInsertText(String text) { insertText(text); }
    @Override public boolean invokeCanConsumeInput() { return canConsumeInput(); }
    @Override public String invokeGetHighlighted() { return getHighlighted(); }
}
