<?php

namespace App\Jobs;

use App\Models\Pedido;
use App\Support\TenantActual;
use Barryvdh\DomPDF\Facade\Pdf;
use Illuminate\Contracts\Queue\ShouldQueue;
use Illuminate\Foundation\Queue\Queueable;
use Illuminate\Support\Facades\Storage;

class GenerarPdfPedido implements ShouldQueue
{
    use Queueable;

    public int $tries = 3;

    public int $backoff = 10;

    public function __construct(public int $pedidoId, public int $tenantId) {}

    public function handle(TenantActual $tenant): void
    {
        $tenant->id = $this->tenantId;
        $pedido = Pedido::with('items', 'vehiculo')->findOrFail($this->pedidoId);
        $ruta = "pdfs/{$this->tenantId}/pedido-{$pedido->id}.pdf";
        Storage::put($ruta, Pdf::loadView('pedido', ['pedido' => $pedido])->output());
        $pedido->update(['pdf_path' => $ruta]);
    }
}
