{% if session.flash is defined %}
    <div class="flash-message" role="status">
        <p>{{ session.flash }}</p>
    </div>
{% endif %}