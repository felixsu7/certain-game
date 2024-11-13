# A Certain (???) Game :: (informal) Game Design Document

# Table of Contents

**TODO**

# TODO List

- Make this document a bit more nicer and properly structured
- Implement "texture cache" of TileManager into EntityManager
- Random world generation ASAP (with noise)
- Moving entities ASAP
- Remove acceleration values on entities and just manipulate velocities directly
- Pushing around other entities (physics)
- Solid blocks/tiles
- Implement touch/mouse input translation to world space
- Basic UI
- Basic saving
- Basic scenes like title settings
- Basic settings
- Proper debugging system
- Place and destroy tiles
- Item and Inventory system
- Control UI for mobile/touch
- Implement proper keymapping on InputManager and custom keymaps

# Issues

- DrawManager does not support something like layering, this is for good (just look at what happened before Day 8.3), but how to do like stacked tiles and entities under higher tiles? (z-indexing?)
- The "culling system" of TileManager is always done on every movement instead of, lets say, at least few seconds of movement, (Chunking?)
- How will the game world expand so its actually infinite? (Chunking?)
- Tile registation is kinda wack right now (TileRegisterOptions?)
- Iterating every tile in the game world is very bad... (Chunking? + Only get tiles that are visible? (for remakeTexture))
- How the player / main character is treated as "special"? (StateManager/WorldManager?)
- How does different types of entities and tiles have differing states when there should be only one Tile/Entity struct? (generic state struct and/or StateManager/WorldManager?)
- - StateManager it is
- Problem #1 of Spritesheets below
- Weird behavior at tiles rendering when window size changes ~~and zooming~~

# Game Design

- reserved

# Technical Details

## Scenes

- Title screen
- Setting screen
- Load saves screen
- Game screen

## Managers / System

**[Low Level]**: Different implementations exists for different platforms (desktop, web and mobile, for example)
**[NYI]**: Not yet implemented

- AssetManager: Handles assets and loading them into usable state, currently handling only PNGs
- - FileManager (NYI): Handles files directly at a low level, currently fs.FS does this
- WorldManager: Handles the game world, which contains the Entity, Tile and Generation Managers
- - EntityManager: Handles Entities, holding, updating and drawing them into the screen
- - TileManager: Same as EntityManager, but for tiles
- - GenerationManager: Handles world generation, where the procedural content is created
- - - WFCManager (NYI): Handles Wave Function Collapse algorithm
- - - NoiseManager (NYI): Handles random noise algorithms **(Main Noise: OpenSimplexNoise)**
- InputManager: Handles input, maps keyboard and mouse inputs into usable state, keymapping happens here
- - MouseManager (NYI): Handles mouse/touch input specifically
- TimeManager: Handles time, computes the delta time for use on other systems as well as maybe getting real life time
- AudioManager: Handles audio, NYI
- SaveManager: Handles saving and loading, NYI
- - PersistenceManager (NYI): Handles persistence state at a low level
- DrawManager: Handles windows, zooming, camera and drawing, **All draw calls should be directed at the DrawManager and not directly through Ebitengine**
- DebugManager: Handles debugging, giving you items, showing debug info and gizmos, etc. NYI
- SceneManager: Handles scenes or "rooms", like the title screen, settings, game session, etc. NYI
- - CinematicManager (NYI): Handles Cinematics, like cutscenes, etc.
- - EffectManager (NYI): Handles visual effects and particles
- - ShaderManager (NYI): Handles GPU shaders for visuals
- PhysicsManager: Handles physics, AABBs, stuff like that, NYI, **Should be under WorldManager**
- - RaycastManager (NYI): Handles Raycasting, for fog of war and guns, etc
- UIManager (NYI): Handles user interfaces, calling into InputManager
- - TextManager (NYI): Handles text
- AnimationManager (NYI): Handles animations for tiles and entities, **Should be under SpritesheetManager if it gets promoted**
- StateManager (NYI): Handles the global game state, contains the current game session/state **and possibly WorldManager**
- NetworkingManager (NYI): Handles networking and multiplayer, this should be done when theres actually a decent game to be played

### Not managers or systems but considered as one

- Spritesheets: Handles spritesheets, picking the correct sprite, etc, **Should be a manager, look below how**

For Spritesheets, it should be a top-level manager that TileManager, EntityManager and others calls into to get sprites to draw, instead storing the spritesheets in the tiles/entities themselves, maybe a sprite_id or a describer of sorts that tells what sprite should be drawn

- Problem #1: This and probably the current way the entities gets drawn, is inflexible in that entities are limited on how they get drawn, maybe a "describer struct" could work that tells how it should be drawn, offsets, animations, sprite_ids, etc. But this could be bad on performance

For FileManager and PersistenceManager, possibly combine them two into a top level one, or maybe not!
