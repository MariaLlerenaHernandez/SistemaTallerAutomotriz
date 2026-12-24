<?php

namespace App\Models;

use App\Support\TenantActual;
use Illuminate\Database\Eloquent\Builder;

/** Filtra y asigna tenant_id. Sin tenant activo no devuelve ninguna fila. */
trait PerteneceATenant
{
    protected static function bootPerteneceATenant(): void
    {
        static::addGlobalScope('tenant', function (Builder $q) {
            $q->where($q->getModel()->qualifyColumn('tenant_id'), app(TenantActual::class)->id ?? 0);
        });
        static::creating(fn ($m) => $m->tenant_id = app(TenantActual::class)->id);
    }
}
