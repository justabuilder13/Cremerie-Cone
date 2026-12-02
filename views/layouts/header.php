<!DOCTYPE html>
<html lang="fr-CA">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>{{ title }} - Cône Fraise</title>
    <script type="module" src="{{ asset }}/js/nav.js"></script>
    <link rel="stylesheet" href="{{ asset }}/css/style.css">
    {% for script in scripts %}
    <script type="module" src="{{ asset }}/js/{{ script }}"></script>
    {% endfor %}
</head>
<body>
    <header>
        {{ include('layouts/nav.php') }}
    </header>

    <main>
        {{ include('layouts/messages.php') }}