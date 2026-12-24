<?php

// Uso: php scripts/e2e.php           flujo completo
//      php scripts/e2e.php ver 1     comprueba que el pedido 1 sigue existiendo
$base = getenv('E2E_URL') ?: 'http://web:8080';
$clave = getenv('DEMO_PASSWORD') ?: exit("Falta DEMO_PASSWORD\n");

function api(string $metodo, string $ruta, ?array $cuerpo = null, ?string $token = null): array
{
    global $base;
    $c = curl_init($base.$ruta);
    $h = ['Accept: application/json', 'Content-Type: application/json'];
    if ($token) {
        $h[] = "Authorization: Bearer $token";
    }
    curl_setopt_array($c, [CURLOPT_CUSTOMREQUEST => $metodo, CURLOPT_HTTPHEADER => $h, CURLOPT_RETURNTRANSFER => true]);
    if ($cuerpo !== null) {
        curl_setopt($c, CURLOPT_POSTFIELDS, json_encode($cuerpo));
    }
    $r = curl_exec($c);

    return [curl_getinfo($c, CURLINFO_HTTP_CODE), json_decode((string) $r, true), (string) $r];
}

function espera(string $que, int $obtenido, int $esperado): void
{
    echo ($obtenido === $esperado ? 'OK   ' : 'FALLA')." $que (HTTP $obtenido)\n";
    if ($obtenido !== $esperado) {
        exit(1);
    }
}

function entrar(string $tenant, string $rol): string
{
    global $clave;
    [$c, $j] = api('POST', '/login', ['tenant' => $tenant, 'email' => "$rol@$tenant.test", 'password' => $clave]);
    espera("login $rol@$tenant", $c, 200);

    return $j['token'];
}

$admin = entrar('autotech', 'admin');

if (($argv[1] ?? '') === 'ver') {
    [$c, $j] = api('GET', '/pedidos/'.(int) $argv[2], null, $admin);
    espera("el pedido {$argv[2]} persiste, estado ".($j['estado'] ?? '?'), $c, 200);
    exit;
}

[$c, $v] = api('GET', '/vehiculos', null, $admin);
espera('listar vehículos', $c, 200);
[$c, $p] = api('POST', '/pedidos', ['vehiculo_id' => $v['data'][0]['id'], 'motivo' => 'Cambio de aceite',
    'items' => [['descripcion' => 'Aceite 15W-40', 'cantidad' => 2, 'precio_unitario' => 39]]], $admin);
espera('POST /pedidos', $c, 201);
$id = $p['id'];
[$c] = api('PUT', "/pedidos/$id/estado", ['estado' => 'en_diagnostico'], $admin);
espera("PUT /pedidos/$id/estado", $c, 200);
[$c] = api('PUT', "/pedidos/$id/estado", ['estado' => 'entregado'], $admin);
espera('transición inválida rechazada', $c, 409);

for ($i = 0; $i < 30; $i++) {
    [$c, , $pdf] = api('GET', "/pedidos/$id/pdf", null, $admin);
    [, $p] = api('GET', "/pedidos/$id", null, $admin);
    if ($c === 200 && $p['notificado_en']) {
        break;
    }
    sleep(1);
}
espera('PDF generado por el worker', $c, 200);
espera('correo procesado por el worker', $p['notificado_en'] ? 200 : 0, 200);

$otro = entrar('pacifico', 'admin');
[$c] = api('GET', "/pedidos/$id", null, $otro);
espera('otro tenant no puede leer', $c, 404);
[$c] = api('PUT', "/pedidos/$id/estado", ['estado' => 'cancelado'], $otro);
espera('otro tenant no puede modificar', $c, 404);
[$c] = api('POST', '/pedidos', ['vehiculo_id' => $v['data'][0]['id'], 'motivo' => 'x',
    'items' => [['descripcion' => 'x', 'cantidad' => 1, 'precio_unitario' => 1]]], $otro);
espera('otro tenant no puede usar un vehículo ajeno', $c, 422);
[$c] = api('GET', '/pedidos');
espera('sin token', $c, 401);

echo "\nFlujo completo correcto. Pedido creado: $id\n";
