package dev.astral.bossscreen.mixin;

import java.lang.reflect.Field;
import org.spongepowered.asm.mixin.Mixin;
import org.spongepowered.asm.mixin.Pseudo;
import org.spongepowered.asm.mixin.Unique;
import org.spongepowered.asm.mixin.injection.At;
import org.spongepowered.asm.mixin.injection.Inject;
import org.spongepowered.asm.mixin.injection.callback.CallbackInfo;

/**
 * Qliphoth Awakening (fdbosses) 3.2: BaseBossScreen.renderSkillInfo dereferences
 * skillInfoWidget without a null check, which crashes the Geburah boss screen.
 * Skip drawing the skill info panel while the widget does not exist yet.
 */
@Pseudo
@Mixin(targets = "com.finderfeed.fdbosses.client.boss_screen.BaseBossScreen", remap = false)
public abstract class BaseBossScreenMixin {
    @Unique
    private static Field astral$widgetField;
    @Unique
    private static boolean astral$lookedUp;

    @Inject(method = "renderSkillInfo", at = @At("HEAD"), cancellable = true, require = 0, remap = false)
    private void astral$skipMissingSkillInfo(CallbackInfo ci) {
        Field f = astral$field(this.getClass());
        if (f == null) return;
        try {
            if (f.get(this) == null) ci.cancel();
        } catch (IllegalAccessException ignored) {
        }
    }

    @Unique
    private static Field astral$field(Class<?> start) {
        if (astral$lookedUp) return astral$widgetField;
        for (Class<?> c = start; c != null; c = c.getSuperclass()) {
            try {
                Field f = c.getDeclaredField("skillInfoWidget");
                f.setAccessible(true);
                astral$widgetField = f;
                break;
            } catch (NoSuchFieldException ignored) {
            } catch (RuntimeException e) {
                break;
            }
        }
        astral$lookedUp = true;
        return astral$widgetField;
    }
}
