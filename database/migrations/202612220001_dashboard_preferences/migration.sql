-- Personal presentation settings only. No record, access or source changes.
CREATE TABLE "preferensi_dashboard" (
    "pengguna_id" UUID NOT NULL,
    "profil" VARCHAR(16) NOT NULL CHECK ("profil" IN ('mrb', 'tk')),
    "revisi" INTEGER NOT NULL DEFAULT 1 CHECK ("revisi" > 0),
    "tampilan" JSONB NOT NULL CHECK (jsonb_typeof("tampilan") = 'object'),
    "diubah_pada" TIMESTAMPTZ(6) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT "preferensi_dashboard_pkey" PRIMARY KEY ("pengguna_id", "profil"),
    CONSTRAINT "preferensi_dashboard_pengguna_id_fkey" FOREIGN KEY ("pengguna_id")
        REFERENCES "pengguna"("id") ON DELETE CASCADE ON UPDATE CASCADE
);
