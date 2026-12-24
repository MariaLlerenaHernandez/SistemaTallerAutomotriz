<!doctype html>
<meta charset="utf-8">
<style>body{font-family:DejaVu Sans;font-size:12px}table{width:100%;border-collapse:collapse}td,th{border:1px solid #999;padding:4px}</style>
<h2>Orden de servicio #{{ $pedido->id }}</h2>
<p>Placa: {{ $pedido->vehiculo->placa }} · Cliente: {{ $pedido->vehiculo->cliente_nombre }}<br>
Estado: {{ $pedido->estado }}<br>Motivo: {{ $pedido->motivo }}</p>
<table>
<tr><th>Descripción</th><th>Cantidad</th><th>P. unitario</th></tr>
@foreach ($pedido->items as $item)
<tr><td>{{ $item->descripcion }}</td><td>{{ $item->cantidad }}</td><td>{{ $item->precio_unitario }}</td></tr>
@endforeach
</table>
<p><b>Total: {{ $pedido->total }}</b></p>
