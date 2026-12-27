CREATE TABLE project_memory_candidates (
 id TEXT PRIMARY KEY,
 space_id TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
 source_id TEXT NOT NULL REFERENCES document_sources(id) ON DELETE CASCADE,
 request_id TEXT NOT NULL,
 project_id TEXT NOT NULL,
 project_name TEXT NOT NULL DEFAULT '',
 kind TEXT NOT NULL CHECK(kind IN ('decision','fact','question')),
 title TEXT NOT NULL,
 content TEXT NOT NULL,
 source TEXT NOT NULL,
 evidence_document_id TEXT NOT NULL DEFAULT '',
 evidence_revision TEXT NOT NULL DEFAULT '',
 review_on TEXT NOT NULL DEFAULT '',
 run_id TEXT NOT NULL DEFAULT '',
 submitter_token_id TEXT NOT NULL,
 resolution TEXT NOT NULL CHECK(resolution IN ('verified_document','verified_run','duplicate','conflict','expired','evidence_changed','needs_evidence','question','manual','verification_failed')),
 submitted_by TEXT NOT NULL,
 created_at TEXT NOT NULL,
 status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','accepted','ignored')),
 reviewed_by TEXT NOT NULL DEFAULT '',
 reviewed_at TEXT NOT NULL DEFAULT '',
 entry_id TEXT NOT NULL UNIQUE,
 document_id TEXT NOT NULL DEFAULT '',
 document_revision TEXT NOT NULL DEFAULT '',
 UNIQUE(space_id,request_id),
 CHECK((evidence_document_id='')=(evidence_revision='')),
 CHECK((status='pending' AND resolution IN ('conflict','expired','evidence_changed','needs_evidence','question','verification_failed')) OR
       (status='accepted' AND resolution IN ('manual','verified_document','verified_run')) OR
       (status='ignored' AND resolution IN ('manual','duplicate'))),
 CHECK((status='accepted' AND document_id<>'' AND document_revision<>'') OR
       (status<>'accepted' AND document_id='' AND document_revision='')),
 CHECK((status='pending' AND reviewed_at='' AND reviewed_by='') OR
       (status<>'pending' AND reviewed_at<>'' AND reviewed_by<>''))
);
CREATE INDEX project_memory_candidates_inbox ON project_memory_candidates(space_id,status,created_at DESC,id DESC);
