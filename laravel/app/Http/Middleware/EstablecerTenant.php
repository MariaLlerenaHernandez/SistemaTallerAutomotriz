<?php

namespace App\Http\Middleware;

use App\Support\TenantActual;
use Closure;
use Illuminate\Http\Request;

class EstablecerTenant
{
    public function handle(Request $request, Closure $next)
    {
        $actual = app(TenantActual::class);
        $actual->id = $request->user()->tenant_id;
        try {
            return $next($request);
        } finally {
            $actual->id = null;
        }
    }
}
