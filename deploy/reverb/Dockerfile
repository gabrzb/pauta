FROM docker.io/library/php:8.4-cli-alpine
COPY --from=docker.io/library/composer:2 /usr/bin/composer /usr/bin/composer
# Without ev, PHP's event loop stops at 1024 connections.
RUN apk add --no-cache --virtual .build $PHPIZE_DEPS \
    && docker-php-ext-install pcntl \
    && pecl install ev \
    && docker-php-ext-enable ev \
    && apk del .build
WORKDIR /srv
RUN composer create-project --no-dev --no-interaction --no-scripts laravel/laravel . v13.11.0 \
    && composer require --no-interaction --update-no-dev laravel/reverb:1.15.0 \
    && adduser -D -u 1000 reverb \
    && chown -R reverb storage bootstrap/cache
ENV APP_ENV=production APP_DEBUG=false LOG_CHANNEL=stderr CACHE_STORE=file
USER reverb
EXPOSE 8080
CMD ["php", "artisan", "reverb:start"]
