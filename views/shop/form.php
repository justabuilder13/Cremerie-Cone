<fieldset class="shop-images">
    <legend>Images</legend>

    {% for number in 1..3 %}
        {% set url = 'image' ~ number ~ '_url' %}
        {% set caption = 'image' ~ number ~ '_caption' %}
        <div class="shop-image">
            <h2>Image {{ number }} {% if number == 1 %}(obligatoire){% else %}(facultative){% endif %}</h2>

            <label for="{{ url }}">URL</label>
            <input type="url" id="{{ url }}" name="{{ url }}" value="{{ shop[url] ?? '' }}" placeholder="https://" {% if errors[url] is defined %}aria-invalid="true" aria-describedby="{{ url }}-error"{% endif %} {% if number == 1 %}required{% endif %}>
            {% if errors[url] is defined %}
                <p class="form-error" id="{{ url }}-error">{{ errors[url] }}</p>
            {% endif %}

            {# Aperçu et erreur de chargement #}
            <img class="image-preview" data-preview-for="{{ url }}" alt="Aperçu de l’image {{ number }}" hidden>
            <p class="form-error" id="{{ url }}-load-error" aria-live="polite" hidden></p>

            <label for="{{ caption }}">Légende</label>
            <input type="text" id="{{ caption }}" name="{{ caption }}" value="{{ shop[caption] ?? '' }}" maxlength="255" {% if errors[caption] is defined %}aria-invalid="true" aria-describedby="{{ caption }}-error"{% endif %} {% if number == 1 %}required{% endif %}>
            {% if errors[caption] is defined %}
                <p class="form-error" id="{{ caption }}-error">{{ errors[caption] }}</p>
            {% endif %}
        </div>
    {% endfor %}

    {# Cachés sans JS : les 3 images restent affichées #}
    <button type="button" id="add-image" class="button button--secondary" hidden>Ajouter une image</button>
    <button type="button" id="remove-image" class="button button--danger" hidden>Retirer une image</button>
</fieldset>

<script type="module" src="{{ asset }}/js/image-preview.js"></script>
<script type="module" src="{{ asset }}/js/repeatable-fields.js"></script>