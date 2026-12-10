# How do you correct a timetable and retire a stale clue?

_Lead:_ **Replace one complete document, retire its missing section and check that the other institution’s card survives.**

## Predict the final state
Start with the three rows from lesson 17. In the new edition the archive closes at six and the reception desk has disappeared. The pool has sent no update. Draw a before-and-after table for archive/hours, archive/desk and pool/hours. How many rows should survive? Two. An upsert alone would update the hour but retain the stale desk reference.
## Read the deletion boundary
A **complete document snapshot** contains all current sections of one document at a point in time. A **partial update** reports only changed sections. A missing desk means removal in the former; the latter tells you nothing about the desk. Our editor deliberately supplied a complete snapshot of archive alone. The script stores it in revision, updates the hours and removes rows of that document whose keys are absent from revision. NOT EXISTS means that a search found no such pair. The old.doc_id condition restricts the operation to the archive.

```sh
docker compose exec -T db psql -U student -d archive -v ON_ERROR_STOP=1 -f /lab/19-revision.sql
```

Expect “The archive closes at six.” and “The pool opens on Sunday.” Run the script again. The same two rows remain. Text and vector are written together: for a real archive, encode the new text again. Here the hand-assigned direction for the archive topic remains [3,0].
## Try an uncommitted edit
The script applies the changes in one transaction. A **write lock** makes another writer wait until this one finishes. Our small lab locks the entire table; ordinary reads still work. In your copy run 17-ledger.sql to restore the three original rows. Replace the final COMMIT in 19-revision.sql with ROLLBACK, an explicit cancellation, and run it. SELECT inside the transaction shows two rows. Open a new session with the lesson 18 command. It still sees three rows and a noon closing. Explain the difference between an intermediate result and a saved edition. Restore COMMIT and finish the revision.

## What if the editor withdraws the entire document?
In your lab database test a withdrawal. Run the SQL below in a new psql session. BEGIN opens a transaction; DELETE removes every passage belonging to the named document. Predict what SELECT will show. Only pool/hours should remain. ROLLBACK restores the starting state of the experiment.

```sh
docker compose exec db psql -U student -d archive
```

```sql
BEGIN;
DELETE FROM passages WHERE doc_id = 'archive';
SELECT doc_id, part_id FROM passages;
ROLLBACK;
```

To leave psql, type `\q`.

![How do you correct a timetable and retire a stale clue?](/static/course/ai-engineer/revision.webp)

[Lab source](/course/ai-engineer/source?lang=en&file=lab/catalog/19-revision.sql) · [Audio (MP3)](/static/course/ai-engineer/19-en.mp3)

Audio transcript — First establish whether the editor delivered the entire document or a partial correction. Only the complete snapshot establishes that an absent section of that document should be retired.
