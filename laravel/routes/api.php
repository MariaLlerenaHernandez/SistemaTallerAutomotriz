<?php

use App\Http\Controllers\AuthController;
use App\Http\Controllers\PedidoController;
use App\Http\Controllers\VehiculoController;
use Illuminate\Support\Facades\Route;

Route::pattern('pedido', '[0-9]{1,18}');

Route::post('login', [AuthController::class, 'login'])->middleware('throttle:login');

Route::middleware(['auth:sanctum', 'tenant'])->group(function () {
    Route::post('logout', [AuthController::class, 'logout']);
    Route::get('vehiculos', [VehiculoController::class, 'index']);
    Route::post('vehiculos', [VehiculoController::class, 'store'])->middleware('rol:admin,recepcion');
    Route::get('pedidos', [PedidoController::class, 'index']);
    Route::post('pedidos', [PedidoController::class, 'store'])->middleware('rol:admin,recepcion');
    Route::get('pedidos/{pedido}', [PedidoController::class, 'show']);
    Route::get('pedidos/{pedido}/pdf', [PedidoController::class, 'pdf']);
    Route::put('pedidos/{pedido}/estado', [PedidoController::class, 'estado'])->middleware('rol:admin,mecanico');
});
