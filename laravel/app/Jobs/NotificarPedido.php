<?php

namespace App\Jobs;

use App\Mail\EstadoPedido;
use App\Models\Pedido;
use App\Support\TenantActual;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Support\Facades\Mail;

class NotificarPedido implements ShouldQueue
{
    use Queueable;

    public int $tries = 3;

    public int $backoff = 10;

    public function __construct(public int $pedidoId, public int $tenantId) {}

    public function handle(TenantActual $tenant): void
    {
        $tenant->id = $this->tenantId;
        $pedido = Pedido::with('vehiculo')->findOrFail($this->pedidoId);
        Mail::to($pedido->vehiculo->cliente_email)->send(new EstadoPedido($pedido));
        $pedido->update(['notificado_en' => now()]);
    }
}
