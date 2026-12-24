<?php

use App\Http\Middleware\EstablecerTenant;
use App\Http\Middleware\Rol;
use Illuminate\Foundation\Application;
use Illuminate\Foundation\Configuration\Exceptions;
use Illuminate\Foundation\Configuration\Middleware;
use Illuminate\Routing\Middleware\SubstituteBindings;

return Application::configure(basePath: dirname(__DIR__))
    ->withRouting(api: __DIR__.'/../routes/api.php', health: '/up', apiPrefix: '')
    ->withMiddleware(function (Middleware $middleware): void {
        $middleware->alias(['tenant' => EstablecerTenant::class, 'rol' => Rol::class]);
        // El tenant se fija después de autenticar y antes de resolver modelos de la ruta.
        $middleware->prependToPriorityList(SubstituteBindings::class, EstablecerTenant::class);
        $middleware->redirectGuestsTo(fn () => null);
    })
    ->withExceptions(function (Exceptions $exceptions): void {
        $exceptions->shouldRenderJsonWhen(fn () => true);
    })->create();
