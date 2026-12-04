# The notes module's words

Each type of the domain, what it means here, and what makes one.

- **Note**: a short text a person or an agent keeps: its title, its body, its tags, when it was made, and its id. Made by `New`, untagged; adding one sets its tags.
- **Title**: what a note is called: trimmed, 1 to 80 characters, with at least one ASCII letter or digit once accents are dropped, to name the note by. Made by `ParseTitle`.
- **NoteID**: the name a note is stored and found under: its title's slug and the UTC second it was made (`buy-milk-20261030t220509`). A second note with the same title in the same second gets the same id, and adding it is refused. Made by `New`; `ParseNoteID` checks one read back: lowercase letters and digits joined by single hyphens.
- **Tag**: a word a note is sorted by, to find the notes of a subject again: trimmed, 1 to 30 characters, kept in lowercase, so tags that differ only by case are one tag. A note has at most 10. Made by `ParseTag`; `ParseTags` makes a note's, once each, in the order given.
- **Word**: what a search looks for in the notes' titles: trimmed, not blank, kept in lowercase; a title holds it when it appears anywhere in it, whatever its case, even inside a longer word. Made by `ParseWord`.
