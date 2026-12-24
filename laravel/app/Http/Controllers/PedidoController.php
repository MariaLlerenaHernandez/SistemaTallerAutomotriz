<?php

namespace App\Http\Controllers;

use App\Jobs\GenerarPdfPedido;
use App\Jobs\NotificarPedido;
use App\Models\Pedido;
use App\Support\TenantActual;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Illuminate\Support\Facades\Storage;
use Illuminate\Validation\Rule;

class PedidoController
{
    public function index()
    {
        return Pedido::with('items', 'vehiculo')->latest('id')->paginate(50);
    }

    public function show(Pedido $pedido)
    {
        return $pedido->load('items', 'vehiculo');
    }

    public function store(Request $request)
    {
        $d = $request->validate([
            // exists no usa el scope global: hay que filtrar por tenant a mano.
            'vehiculo_id' => ['required', 'integer', Rule::exists('vehiculos', 'id')->where('tenant_id', app(TenantActual::class)->id)],
            'motivo' => 'required|string|max:500',
            'items' => 'required|array|min:1|max:50',
            'items.*.descripcion' => 'required|string|max:200',
            'items.*.cantidad' => 'required|integer|min:1|max:1000',
            'items.*.precio_unitario' => 'required|numeric|min:0|max:100000',
        ]);

        $pedido = DB::transaction(function () use ($d) {
            $total = collect($d['items'])->sum(fn ($i) => round($i['cantidad'] * $i['precio_unitario'], 2));
            $pedido = Pedido::create(['vehiculo_id' => $d['vehiculo_id'], 'motivo' => $d['motivo'], 'estado' => 'ingresado', 'total' => $total]);
            $pedido->items()->createMany($d['items']);

            return $pedido;
        });
        $this->encolar($pedido);

        return response()->json($pedido->load('items', 'vehiculo'), 201);
    }

    public function estado(Request $request, Pedido $pedido)
    {
        $d = $request->validate(['estado' => ['required', Rule::in(array_keys(Pedido::TRANSICIONES))]]);

        DB::transaction(function () use ($pedido, $d) {
            // Bloqueo de fila: dos cambios simultáneos no pueden saltarse la máquina de estados.
            $actual = Pedido::lockForUpdate()->findOrFail($pedido->id);
            abort_unless(in_array($d['estado'], Pedido::TRANSICIONES[$actual->estado], true), 409,
                "No se puede pasar de {$actual->estado} a {$d['estado']}");
            $actual->update(['estado' => $d['estado']]);
        });
        $this->encolar($pedido);

        return $pedido->refresh()->load('items', 'vehiculo');
    }

    public function pdf(Pedido $pedido)
    {
        abort_unless($pedido->pdf_path && Storage::exists($pedido->pdf_path), 404, 'El PDF aún se está generando');

        return Storage::download($pedido->pdf_path, "pedido-{$pedido->id}.pdf");
    }

    private function encolar(Pedido $pedido): void
    {
        NotificarPedido::dispatch($pedido->id, $pedido->tenant_id);
        GenerarPdfPedido::dispatch($pedido->id, $pedido->tenant_id);
    }
}
