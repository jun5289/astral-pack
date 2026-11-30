# ASTRAL Economy Guard compatibility 0.2.0

Requires Minecraft 1.21.1, Fabric Loader 0.20.1, Kilt 21.1.19, and SSTEAM Economy Guard 1.0.6. Tested with Ars Nouveau 5.14.0, Qliphoth Awakening 3.2 and the 0.17.11 server mod set. Install both files together while the server is stopped.

- Put `astral-economy-recipe-compat-0.2.0.jar` in `mods/`.
- Put `astral-economy-loot-containment.zip` in the active world's `datapacks/` folder.
- Back up `config/ssteam-economy-guard/approved-mods.json` and add the following entry while preserving the existing approvals.

```json
"astral-economy-recipe-compat-0.2.0.jar": "eca01dbcb087c22d5e05e645c3a9faaa4db5558277ded25b3f8018328c071ab3"
```

Start the server and check that the log reports the data pack and a completed Economy Guard audit. On the tested pack the audit verified 7,659 paths with 844 sellable and 30 blocked listings. The food pricing and sale policy come from the installed Economy Guard configuration.

The data pack temporarily restricts nine Ars Nouveau recipes with unsupported loot sources. These include six Alakarkinos loot conversions, two Dispel loot conversions and the bat summoning recipe. The Qliphoth weapon-core crafting result is limited to one item per craft. The remaining restrictions stay active.

To revert, stop the server, remove the compatibility JAR and the data pack, and restore the previous approved-mods configuration. Removing the data pack restores the original loot recipes. The original Economy Guard can block selling with this mod set after reverting.
