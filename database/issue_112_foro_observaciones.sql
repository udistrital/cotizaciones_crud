BEGIN;

-- Plazo independiente de observaciones para cada versión de la solicitud.
ALTER TABLE "cotizaciones"."hist_mst_solicitud_cotizacion"
ADD COLUMN IF NOT EXISTS "fecha_limite_observaciones" timestamptz;

COMMENT ON COLUMN
"cotizaciones"."hist_mst_solicitud_cotizacion"."fecha_limite_observaciones"
IS 'Fecha y hora límite para recibir observaciones de proveedores correspondientes a esta versión.';

-- Vinculación de cada observación con su versión original.
-- Nullable para conservar registros históricos sin asignación arbitraria.
ALTER TABLE "cotizaciones"."solicitud_cotizacion_observacion_proveedor"
ADD COLUMN IF NOT EXISTS "hist_mst_solicitud_cotizacion_id" integer;

-- Índice para consultar las observaciones de una versión.
CREATE INDEX IF NOT EXISTS
"idx_solicitud_cotizacion_observacion_proveedor_hist_mst_id"
ON "cotizaciones"."solicitud_cotizacion_observacion_proveedor"
("hist_mst_solicitud_cotizacion_id");

-- Integridad referencial, evitando duplicar la restricción.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname =
            'fk_solicitud_cotizacion_observacion_proveedor_hist_mst'
          AND conrelid =
            'cotizaciones.solicitud_cotizacion_observacion_proveedor'::regclass
    ) THEN
        ALTER TABLE
            "cotizaciones"."solicitud_cotizacion_observacion_proveedor"
        ADD CONSTRAINT
            "fk_solicitud_cotizacion_observacion_proveedor_hist_mst"
        FOREIGN KEY ("hist_mst_solicitud_cotizacion_id")
        REFERENCES "cotizaciones"."hist_mst_solicitud_cotizacion" ("id")
        DEFERRABLE INITIALLY IMMEDIATE;
    END IF;
END
$$;

COMMENT ON COLUMN
"cotizaciones"."solicitud_cotizacion_observacion_proveedor"."hist_mst_solicitud_cotizacion_id"
IS 'Versión de la solicitud a la que pertenece originalmente la observación.';

COMMIT;
