<?php

echo '<h1>PHP fonctionne!</h1>';
echo '<p>Version de PHP : ' . phpversion() . '</p>';
echo '<p>URL demandée : ' . htmlspecialchars($_SERVER['REQUEST_URI']) . '</p>';