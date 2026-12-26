export default {
    anyDate: 'Any date',
    last7: 'Last 7 days',
    last30: 'Last 30 days',
    everything: 'Everything',
    anyone: 'Anyone',
    anywhere: 'Anywhere',
    placeholder: 'Search messages, files, channels and people',
    filters: 'Filters',
    from: 'From',
    in: 'In',
    date: 'Date',
    type: 'Type',
    nothing: (q: string): string =>
        q
            ? `Nothing found for “${q}”. Try another term or remove filters.`
            : 'Nothing found. Try another term or remove filters.',
    messagesCount: (n: number): string => `Messages · ${n}`,
    filesCount: (n: number): string => `Files · ${n}`,
    code: '[code]',
    archived: 'archived',
    navigate: 'navigate',
    open: 'open',
    filterKey: 'filters',
    closeKey: 'close',
};
