<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;

class Rol
{
    public function handle(Request $request, Closure $next, string ...$roles)
    {
        abort_unless(in_array($request->user()->rol, $roles, true), 403, 'Su rol no permite esta operación');

        return $next($request);
    }
}
