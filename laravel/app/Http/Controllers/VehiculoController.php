<?php

namespace App\Http\Controllers;

use App\Models\Vehiculo;
use App\Support\TenantActual;
use Illuminate\Http\Request;
use Illuminate\Validation\Rule;

class VehiculoController
{
    public function index()
    {
        return Vehiculo::orderBy('id')->paginate(50);
    }

    public function store(Request $request)
    {
        $d = $request->validate([
            'placa' => ['required', 'string', 'max:12', Rule::unique('vehiculos')->where('tenant_id', app(TenantActual::class)->id)],
            'marca' => 'required|string|max:60',
            'modelo' => 'required|string|max:60',
            'cliente_nombre' => 'required|string|max:120',
            'cliente_email' => 'required|email',
        ]);

        return response()->json(Vehiculo::create($d), 201);
    }
}
