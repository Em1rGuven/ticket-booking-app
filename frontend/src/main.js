import './style.css';
import './app.css';

import {
    GetSession,
    Login,
    Register,
    Logout,
    ListRooms,
    CreateRoom,
    JoinEvent,
    LeaveCurrentRoom,
    BookSeat,
    GetMyTickets,
} from '../wailsjs/go/main/App';
import { EventsOn, EventsOff } from '../wailsjs/runtime/runtime';

const appEl = document.querySelector('#app');

function defaultAdminDraft() {
    return {
        title: '',
        desc: '',
        rows: 6,
        cols: 8,
        durationVal: 30,
        durationUnit: 'min',
    };
}

const state = {
    view: 'auth',
    authMode: 'login',
    authMessage: null,
    session: {
        loggedIn: false,
        userId: 0,
        username: '',
        isAdmin: false,
        expiresAt: 0,
    },
    rooms: [],
    roomsLoading: false,
    eventsMessage: null,
    adminDraft: defaultAdminDraft(),
    adminBusy: false,
    adminMessage: null,
    createdHistory: [],
    tickets: [],
    highlightTickets: false,
    currentRoom: null,
    currentStreamGen: 0,
    joiningRoomId: null,
    pendingSeatUpdates: [],
    bookedSet: new Set(),
    mySeatsInRoom: new Set(),
    selectedSeat: null,
    paymentBusy: false,
    paymentMessage: null,
    streamLive: false,
    streamNotice: null,
    roomExpired: false,
    card: {
        holder: '',
        number: '',
        expiry: '',
        cvv: '',
    },
};

let tickTimer = null;

function seatKey(row, col) {
    return `${row}-${col}`;
}

function escapeHtml(value) {
    return String(value ?? '')
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#39;');
}

function formatUnixMs(ms) {
    if (!ms) return '-';
    const d = new Date(Number(ms));
    if (Number.isNaN(d.getTime())) return '-';
    const pad = (n) => String(n).padStart(2, '0');
    return `${pad(d.getDate())}.${pad(d.getMonth() + 1)}.${d.getFullYear()} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function formatRemaining(ms) {
    const diff = Number(ms) - Date.now();
    if (diff <= 0) return { text: 'Süre Doldu', urgent: true, expired: true };
    const totalSec = Math.floor(diff / 1000);
    const days = Math.floor(totalSec / 86400);
    const hrs = Math.floor((totalSec % 86400) / 3600);
    const mins = Math.floor((totalSec % 3600) / 60);
    const secs = totalSec % 60;
    const pad = (n) => String(n).padStart(2, '0');
    if (days > 0) {
        return { text: `${days} gün ${pad(hrs)}:${pad(mins)}:${pad(secs)}`, urgent: false, expired: false };
    }
    return {
        text: `${pad(hrs)}:${pad(mins)}:${pad(secs)}`,
        urgent: totalSec < 60,
        expired: false,
    };
}

function durationToMs(value, unit) {
    const num = Number(value);
    if (!Number.isFinite(num) || num <= 0) return 0;
    if (unit === 'day') return Math.round(num * 86400 * 1000);
    if (unit === 'hour') return Math.round(num * 3600 * 1000);
    return Math.round(num * 60 * 1000);
}

function formatCardNumber(raw) {
    const digits = raw.replace(/\D/g, '').slice(0, 16);
    return digits.replace(/(.{4})/g, '$1 ').trim();
}

function formatExpiry(raw) {
    const digits = raw.replace(/\D/g, '').slice(0, 4);
    if (digits.length <= 2) return digits;
    return `${digits.slice(0, 2)}/${digits.slice(2)}`;
}

function errText(err) {
    if (!err) return 'Bilinmeyen hata.';
    if (typeof err === 'string') return err;
    if (err.message) return err.message;
    return String(err);
}

function renderAlert(msgObj) {
    if (!msgObj || !msgObj.text) return '';
    return `<div class="alert alert-${msgObj.type}">${msgObj.html ? msgObj.text : escapeHtml(msgObj.text)}</div>`;
}

function buildSeatIcon(kind) {
    const symbolId =
        kind === 'booked'
            ? 'seat-icon-booked'
            : kind === 'selected'
                ? 'seat-icon-selected'
                : 'seat-icon-free';
    return `<svg class="seat-svg" viewBox="0 0 100 100" aria-hidden="true"><use href="#${symbolId}"></use></svg>`;
}

function syncMySeatsForCurrentRoom() {
    state.mySeatsInRoom = new Set();
    if (!state.currentRoom) return;
    for (const t of state.tickets) {
        if (t.roomId === state.currentRoom.roomId) {
            state.mySeatsInRoom.add(seatKey(t.row, t.col));
        }
    }
}

function renderHeader() {
    let actions = '';
    if (state.session.loggedIn && state.session.isAdmin) {
        actions = `
            <span class="user-pill">Hoş geldin, <b>${escapeHtml(state.session.username)}</b> [Yönetici]</span>
            <button class="btn btn-header" id="btn-logout">Çıkış</button>
        `;
    } else if (state.session.loggedIn) {
        actions = `
            <span class="user-pill">Hoş geldin, <b>${escapeHtml(state.session.username)}</b></span>
            <button class="btn btn-header" id="btn-nav-tickets">Biletlerim (${state.tickets.length})</button>
            <button class="btn btn-header" id="btn-logout">Çıkış</button>
        `;
    } else {
        actions = `<span class="user-pill">Ziyaretçi Oturumu</span>`;
    }
    return `
        <header class="portal-header">
            <div class="brand-area">
                <h1 class="brand-title">Bilet<span class="brand-accent">Matik</span></h1>
            </div>
            <div class="header-actions">${actions}</div>
        </header>
    `;
}

function renderSubnav() {
    let crumbs = '';
    let statusHtml = `<span class="conn-status dot-off">&#9679; Giriş Yapılmadı</span>`;

    if (state.view === 'auth') {
        crumbs = `<b>Üye Girişi / Yeni Kayıt</b>`;
    } else if (state.view === 'admin') {
        crumbs = `<b>Yönetici Paneli</b> &raquo; <b>Etkinlik Oluştur</b>`;
        statusHtml = `<span class="conn-status dot-admin">&#9679; Yönetici Oturumu</span>`;
    } else if (state.view === 'events') {
        crumbs = `<a id="crumb-home">Ana Sayfa</a> &raquo; <b>Etkinlik Listesi</b>`;
        statusHtml = `<span class="conn-status dot-live">&#9679; Oturum Açık</span>`;
    } else if (state.view === 'room' && state.currentRoom) {
        crumbs = `<a id="crumb-home">Ana Sayfa</a> &raquo; <a id="crumb-events">Etkinlikler</a> &raquo; <b>${escapeHtml(state.currentRoom.roomTitle)}</b>`;
        statusHtml = state.streamLive
            ? `<span class="conn-status dot-live">&#9679; Canlı Akış Aktif</span>`
            : `<span class="conn-status dot-off">&#9679; Akış Bekleniyor / Kapalı</span>`;
    }

    return `
        <div class="subnav-bar">
            <div class="breadcrumb">${crumbs}</div>
            <div>${statusHtml}</div>
        </div>
    `;
}

function renderAuthView() {
    const isLogin = state.authMode === 'login';
    return `
        <div class="auth-wrap">
            <div class="retro-box">
                <div class="retro-box-header">
                    <span>${isLogin ? 'Üye Girişi' : 'Yeni Üyelik Kaydı'}</span>
                    <span>BiletMatik Portal</span>
                </div>
                <div class="retro-box-content">
                    <div class="auth-welcome">
                        <b>BiletMatik'e hoş geldiniz!</b><br/>
                        Etkinlikleri görüntülemek, canlı koltuk seçmek ve rezervasyon yapmak için lütfen giriş yapın veya yeni hesap oluşturun.
                    </div>
                    <div class="tabs">
                        <button type="button" class="tab-btn ${isLogin ? 'active' : ''}" id="tab-login">Giriş Yap</button>
                        <button type="button" class="tab-btn ${!isLogin ? 'active' : ''}" id="tab-register">Kayıt Ol</button>
                    </div>
                    ${renderAlert(state.authMessage)}
                    <form id="auth-form">
                        <div class="field">
                            <label for="auth-username">Kullanıcı Adı:</label>
                            <input id="auth-username" type="text" autocomplete="username" placeholder="kullaniciadi" required />
                        </div>
                        <div class="field">
                            <label for="auth-password">Şifre:</label>
                            <input id="auth-password" type="password" autocomplete="${isLogin ? 'current-password' : 'new-password'}" placeholder="******" required />
                        </div>
                        <div style="margin-top: 10px;">
                            <button type="submit" class="btn btn-primary" id="btn-auth-submit">
                                ${isLogin ? 'Giriş Yap »' : 'Kayıt Ol ve Giriş Yap »'}
                            </button>
                        </div>
                    </form>
                </div>
            </div>
        </div>
    `;
}

function getCapacityText(rows, cols) {
    const r = Number(rows);
    const c = Number(cols);
    if (!Number.isInteger(r) || !Number.isInteger(c) || r < 1 || r > 200 || c < 1 || c > 200) {
        return 'Sıra ve sütun sayısı 1 ile 200 arasında tam sayı olmalıdır.';
    }
    return `Toplam kapasite: <b>${r * c} koltuk</b> (${r} sıra &times; ${c} sütun)`;
}

function getExpiryPreviewText(durationVal, durationUnit) {
    const ms = durationToMs(durationVal, durationUnit);
    if (ms < 1000) {
        return 'Geçerli bir satış süresi girin.';
    }
    return `Tahmini satış kapanışı: <b>${formatUnixMs(Date.now() + ms)}</b>`;
}

function renderAdminHistoryBox() {
    if (state.createdHistory.length === 0) return '';
    return `
        <section class="retro-box">
            <div class="retro-box-header orange">
                <span>Bu Oturumda Oluşturulan Etkinlikler</span>
                <span>(${state.createdHistory.length})</span>
            </div>
            <div class="retro-box-content">
                <table class="retro-table">
                    <thead>
                        <tr>
                            <th style="width:30%">Başlık</th>
                            <th style="width:18%">Kapasite</th>
                            <th style="width:22%">Tahmini Kapanış</th>
                            <th style="width:30%">Oda ID</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${state.createdHistory.map((item) => `
                            <tr>
                                <td class="event-title-cell">${escapeHtml(item.title)}</td>
                                <td>${item.rows}&times;${item.cols} (${item.rows * item.cols})</td>
                                <td class="event-date-cell">${formatUnixMs(item.expiresAtMs)}</td>
                                <td class="mono-id">${escapeHtml(item.roomId)}</td>
                            </tr>
                        `).join('')}
                    </tbody>
                </table>
            </div>
        </section>
    `;
}

function renderAdminView() {
    const d = state.adminDraft;
    return `
        <div class="admin-wrap">
            <section class="retro-box">
                <div class="retro-box-header">
                    <span>Yeni Etkinlik Oluştur</span>
                    <span>Yönetici Ekranı</span>
                </div>
                <div class="retro-box-content">
                    <div class="admin-intro">
                        Yeni bir etkinlik ve salon koltuk düzeni tanımlayarak satışa açabilirsiniz. Yönetici hesapları yalnızca bu ekrana erişebilir.
                    </div>
                    ${renderAlert(state.adminMessage)}
                    <form id="create-room-form">
                        <div class="field">
                            <label for="new-room-title">Etkinlik Başlığı:</label>
                            <input id="new-room-title" type="text" maxlength="120" value="${escapeHtml(d.title)}" placeholder="Örn: Yaz Konseri" required ${state.adminBusy ? 'disabled' : ''} />
                        </div>
                        <div class="field">
                            <label for="new-room-desc">Açıklama:</label>
                            <textarea id="new-room-desc" rows="3" maxlength="500" placeholder="Salon ve etkinlik detayları" ${state.adminBusy ? 'disabled' : ''}>${escapeHtml(d.desc)}</textarea>
                        </div>
                        <div class="field-row">
                            <div class="field">
                                <label for="new-room-rows">Sıra Sayısı (1-200):</label>
                                <input id="new-room-rows" type="number" min="1" max="200" step="1" value="${escapeHtml(d.rows)}" required ${state.adminBusy ? 'disabled' : ''} />
                            </div>
                            <div class="field">
                                <label for="new-room-cols">Sütun Sayısı (1-200):</label>
                                <input id="new-room-cols" type="number" min="1" max="200" step="1" value="${escapeHtml(d.cols)}" required ${state.adminBusy ? 'disabled' : ''} />
                            </div>
                        </div>
                        <div class="admin-preview-strip" id="admin-capacity-preview">${getCapacityText(d.rows, d.cols)}</div>
                        <div class="field-row">
                            <div class="field">
                                <label for="new-room-duration">Satış Süresi:</label>
                                <input id="new-room-duration" type="number" min="1" step="1" value="${escapeHtml(d.durationVal)}" required ${state.adminBusy ? 'disabled' : ''} />
                            </div>
                            <div class="field">
                                <label for="new-room-unit">Süre Birimi:</label>
                                <select id="new-room-unit" ${state.adminBusy ? 'disabled' : ''}>
                                    <option value="min" ${d.durationUnit === 'min' ? 'selected' : ''}>Dakika</option>
                                    <option value="hour" ${d.durationUnit === 'hour' ? 'selected' : ''}>Saat</option>
                                    <option value="day" ${d.durationUnit === 'day' ? 'selected' : ''}>Gün</option>
                                </select>
                            </div>
                        </div>
                        <div class="admin-preview-strip" id="admin-expiry-preview">${getExpiryPreviewText(d.durationVal, d.durationUnit)}</div>
                        <div class="admin-actions">
                            <button type="button" class="btn" id="btn-admin-reset" ${state.adminBusy ? 'disabled' : ''}>Temizle</button>
                            <button type="submit" class="btn btn-primary" id="btn-admin-submit" ${state.adminBusy ? 'disabled' : ''}>
                                ${state.adminBusy ? 'Oluşturuluyor...' : 'Etkinlik Oluştur »'}
                            </button>
                        </div>
                    </form>
                </div>
            </section>
            ${renderAdminHistoryBox()}
        </div>
    `;
}

function renderTicketsBox() {
    const items = state.tickets.length
        ? `<ul class="tickets-list">
            ${state.tickets.map((t) => `
                <li class="ticket-item">
                    <div class="ticket-headline">${escapeHtml(t.roomTitle)} - ${formatUnixMs(t.expiresAtMs)}</div>
                    <div class="ticket-meta">
                        <span>Sıra ${t.row}, Koltuk ${t.col}</span>
                        <span class="ticket-ok-badge">&#10003; Onaylandı</span>
                    </div>
                </li>
            `).join('')}
        </ul>`
        : `<div class="empty-note">Henüz alınmış biletiniz bulunmuyor.</div>`;

    return `
        <aside class="retro-box tickets-box ${state.highlightTickets ? 'flash' : ''}" id="tickets-panel">
            <div class="retro-box-header orange">
                <span>Biletlerim</span>
                <span>(${state.tickets.length})</span>
            </div>
            <div class="retro-box-content">${items}</div>
        </aside>
    `;
}

function renderEventsView() {
    let tableContent = '';
    if (state.roomsLoading) {
        tableContent = `<div class="empty-note">Etkinlikler yükleniyor...</div>`;
    } else if (state.rooms.length === 0) {
        tableContent = `<div class="empty-note">Şu anda aktif etkinlik bulunmuyor.</div>`;
    } else {
        tableContent = `
            <table class="retro-table">
                <thead>
                    <tr>
                        <th style="width:26%">Başlık</th>
                        <th style="width:38%">Açıklama</th>
                        <th style="width:23%">Son Tarih</th>
                        <th style="width:13%">İşlem</th>
                    </tr>
                </thead>
                <tbody>
                    ${state.rooms.map((r) => {
                        const rem = formatRemaining(r.expiresAtMs);
                        return `
                            <tr class="event-row" data-room-id="${escapeHtml(r.roomId)}">
                                <td class="event-title-cell">${escapeHtml(r.roomTitle)}</td>
                                <td class="event-desc-cell">${escapeHtml(r.roomDescription || '-')}</td>
                                <td class="event-date-cell">
                                    ${formatUnixMs(r.expiresAtMs)}
                                    <span class="time-left ${rem.urgent ? 'urgent' : ''}" data-expiry="${r.expiresAtMs}">${rem.text}</span>
                                </td>
                                <td style="text-align:center;vertical-align:middle;">
                                    <button type="button" class="btn btn-primary btn-small" data-enter-room="${escapeHtml(r.roomId)}" ${rem.expired ? 'disabled' : ''}>
                                        Gir &raquo;
                                    </button>
                                </td>
                            </tr>
                        `;
                    }).join('')}
                </tbody>
            </table>
        `;
    }

    return `
        <div class="events-layout">
            <div>
                <section class="retro-box">
                    <div class="retro-box-header">
                        <span>Aktif Etkinlikler</span>
                        <button type="button" class="btn btn-header btn-small" id="btn-refresh-rooms">Listeyi Yenile</button>
                    </div>
                    <div class="retro-box-content">
                        ${renderAlert(state.eventsMessage)}
                        ${tableContent}
                    </div>
                </section>
            </div>
            ${renderTicketsBox()}
        </div>
    `;
}

function renderSeatMatrix() {
    const room = state.currentRoom;
    const rows = room.rowCount;
    const cols = room.colCount;
    let html = '<div class="seat-matrix">';

    html += '<div class="seat-row"><div class="row-label"></div>';
    for (let c = 1; c <= cols; c++) {
        html += `<div class="col-header-cell">${c}</div>`;
    }
    html += '</div>';

    for (let r = 1; r <= rows; r++) {
        html += `<div class="seat-row"><div class="row-label">S${r}</div>`;
        for (let c = 1; c <= cols; c++) {
            const key = seatKey(r, c);
            const isBooked = state.bookedSet.has(key);
            const isMine = state.mySeatsInRoom.has(key);
            const isSelected = state.selectedSeat && state.selectedSeat.row === r && state.selectedSeat.col === c;
            const kind = isBooked ? 'booked' : isSelected ? 'selected' : 'free';
            const cls = isBooked
                ? `seat-btn seat-booked${isMine ? ' seat-mine' : ''}`
                : isSelected
                    ? 'seat-btn seat-selected'
                    : 'seat-btn seat-free';
            const title = isBooked
                ? isMine
                    ? `Sizin Biletiniz (Sıra ${r}, Koltuk ${c})`
                    : `Dolu (Sıra ${r}, Koltuk ${c})`
                : `Uygun (Sıra ${r}, Koltuk ${c})`;
            const disabled = isBooked || state.roomExpired || state.paymentBusy ? 'disabled' : '';
            html += `<button type="button" class="${cls}" data-seat="${key}" data-row="${r}" data-col="${c}" title="${title}" ${disabled}>${buildSeatIcon(kind)}<span class="seat-num">${r}-${c}</span></button>`;
        }
        html += '</div>';
    }
    html += '</div>';
    return html;
}

function renderPaymentPanel() {
    const room = state.currentRoom;
    const seat = state.selectedSeat;
    const selectedTaken = seat ? state.bookedSet.has(seatKey(seat.row, seat.col)) : false;

    if (!seat) {
        return `
            <aside class="retro-box">
                <div class="retro-box-header orange">
                    <span>Kart Bilgileri / Ödeme</span>
                </div>
                <div class="retro-box-content">
                    ${renderAlert(state.paymentMessage)}
                    <div class="empty-note">Ödeme yapmak için soldaki <b>yeşil</b> koltuklardan birine tıklayın.</div>
                </div>
            </aside>
        `;
    }

    return `
        <aside class="retro-box">
            <div class="retro-box-header orange">
                <span>Ödeme ve Rezervasyon</span>
                <button type="button" class="btn btn-header btn-small" id="btn-close-pay">Kapat</button>
            </div>
            <div class="retro-box-content">
                <div class="pay-summary">
                    <div><b>Etkinlik:</b> ${escapeHtml(room.roomTitle)}</div>
                    <div><b>Koltuk:</b> Sıra ${seat.row}, Koltuk ${seat.col}</div>
                    <div class="pay-summary-price">
                        <span>Toplam Tutar:</span>
                        <span>250,00 TL</span>
                    </div>
                </div>
                ${renderAlert(state.paymentMessage)}
                <form id="payment-form">
                    <div class="field">
                        <label for="card-holder">Kart Üzerindeki İsim:</label>
                        <input id="card-holder" type="text" value="${escapeHtml(state.card.holder)}" placeholder="Ad Soyad" required ${state.paymentBusy || selectedTaken ? 'disabled' : ''} />
                    </div>
                    <div class="field">
                        <label for="card-number">Kart Numarası:</label>
                        <input id="card-number" type="text" inputmode="numeric" value="${escapeHtml(state.card.number)}" placeholder="4543 1234 5678 9010" required ${state.paymentBusy || selectedTaken ? 'disabled' : ''} />
                    </div>
                    <div class="field-row">
                        <div class="field">
                            <label for="card-expiry">SKT (AA/YY):</label>
                            <input id="card-expiry" type="text" value="${escapeHtml(state.card.expiry)}" placeholder="12/29" required ${state.paymentBusy || selectedTaken ? 'disabled' : ''} />
                        </div>
                        <div class="field">
                            <label for="card-cvv">CVV:</label>
                            <input id="card-cvv" type="text" inputmode="numeric" value="${escapeHtml(state.card.cvv)}" placeholder="123" required ${state.paymentBusy || selectedTaken ? 'disabled' : ''} />
                        </div>
                    </div>
                    <div class="pay-actions">
                        <button type="button" class="btn-link" id="btn-fill-fake" ${state.paymentBusy ? 'disabled' : ''}>Örnek Doldur</button>
                        <button type="submit" class="btn btn-primary" id="btn-pay" ${state.paymentBusy || selectedTaken || state.roomExpired ? 'disabled' : ''}>
                            ${state.paymentBusy ? 'Ödeniyor...' : 'Öde »'}
                        </button>
                    </div>
                </form>
            </div>
        </aside>
    `;
}

function renderRoomView() {
    const room = state.currentRoom;
    const total = room.rowCount * room.colCount;
    const bookedCount = state.bookedSet.size;
    const freeCount = Math.max(0, total - bookedCount);
    const rem = formatRemaining(room.expiresAtMs);

    return `
        <div class="room-topbar">
            <div>
                <button type="button" class="btn btn-small" id="btn-back-events" style="margin-bottom:4px;">&laquo; Etkinlik Listesine Dön</button>
                <h2>${escapeHtml(room.roomTitle)}</h2>
                <div class="room-topbar-desc">${escapeHtml(room.roomDescription || 'Açıklama bulunmuyor.')}</div>
            </div>
            <div class="room-topbar-right">
                <div><b>Son Tarih:</b> ${formatUnixMs(room.expiresAtMs)}</div>
                <span class="room-countdown ${rem.expired ? 'expired' : ''}" id="room-countdown">${rem.text}</span>
            </div>
        </div>
        ${state.streamNotice ? `<div class="alert alert-warn">${escapeHtml(state.streamNotice)}</div>` : ''}
        <div class="room-layout">
            <section class="retro-box">
                <div class="retro-box-header">
                    <span>Salon Koltuk Planı (${room.rowCount} Sıra &times; ${room.colCount} Koltuk)</span>
                    <span id="seat-stats">Uygun: ${freeCount} | Dolu: ${bookedCount}</span>
                </div>
                <div class="retro-box-content">
                    <div class="legend-bar">
                        <div class="legend-items">
                            <span class="legend-item"><svg class="legend-svg" viewBox="0 0 100 100"><use href="#seat-icon-free"></use></svg> Uygun</span>
                            <span class="legend-item"><svg class="legend-svg" viewBox="0 0 100 100"><use href="#seat-icon-booked"></use></svg> Dolu</span>
                            <span class="legend-item"><svg class="legend-svg" viewBox="0 0 100 100"><use href="#seat-icon-selected"></use></svg> Seçili</span>
                        </div>
                        <span>Sizin biletleriniz sarı çerçeveyle işaretlenir.</span>
                    </div>
                    <div class="stage-bar">SAHNE / PERDE</div>
                    <div class="seat-scroll-area" id="seat-scroll">
                        ${renderSeatMatrix()}
                    </div>
                </div>
            </section>
            <div id="payment-slot">${renderPaymentPanel()}</div>
        </div>
    `;
}

function render() {
    if (state.session.loggedIn && state.session.isAdmin && state.view !== 'admin') {
        state.view = 'admin';
    }

    let body = '';
    if (state.view === 'auth') {
        body = renderAuthView();
    } else if (state.view === 'admin') {
        body = renderAdminView();
    } else if (state.view === 'events') {
        body = renderEventsView();
    } else if (state.view === 'room' && state.currentRoom) {
        body = renderRoomView();
    }

    appEl.innerHTML = `
        <div class="portal-shell">
            ${renderHeader()}
            ${renderSubnav()}
            <main class="portal-body">${body}</main>
            <footer class="portal-footer">
                <span>BiletMatik</span>
                <span>Etkinlik &amp; Rezervasyon Portalı</span>
            </footer>
        </div>
    `;
    bindViewEvents();
}

function updateSeatElement(row, col) {
    if (!state.currentRoom) return;
    const key = seatKey(row, col);
    const btn = document.querySelector(`[data-seat="${key}"]`);
    if (!btn) return;

    const isBooked = state.bookedSet.has(key);
    const isMine = state.mySeatsInRoom.has(key);
    const isSelected = state.selectedSeat && state.selectedSeat.row === row && state.selectedSeat.col === col;
    const kind = isBooked ? 'booked' : isSelected ? 'selected' : 'free';

    btn.className = isBooked
        ? `seat-btn seat-booked${isMine ? ' seat-mine' : ''}`
        : isSelected
            ? 'seat-btn seat-selected'
            : 'seat-btn seat-free';
    btn.disabled = isBooked || state.roomExpired || state.paymentBusy;
    btn.title = isBooked
        ? isMine
            ? `Sizin Biletiniz (Sıra ${row}, Koltuk ${col})`
            : `Dolu (Sıra ${row}, Koltuk ${col})`
        : `Uygun (Sıra ${row}, Koltuk ${col})`;

    const useEl = btn.querySelector('use');
    if (useEl) {
        const symbolId =
            kind === 'booked'
                ? 'seat-icon-booked'
                : kind === 'selected'
                    ? 'seat-icon-selected'
                    : 'seat-icon-free';
        useEl.setAttribute('href', `#${symbolId}`);
    }
}

function updateSeatStats() {
    if (!state.currentRoom) return;
    const statsEl = document.getElementById('seat-stats');
    if (!statsEl) return;
    const total = state.currentRoom.rowCount * state.currentRoom.colCount;
    const booked = state.bookedSet.size;
    statsEl.textContent = `Uygun: ${Math.max(0, total - booked)} | Dolu: ${booked}`;
}

function rerenderPaymentSlot() {
    const slot = document.getElementById('payment-slot');
    if (!slot) return;
    slot.innerHTML = renderPaymentPanel();
    bindPaymentEvents();
}

function bindPaymentEvents() {
    const closeBtn = document.getElementById('btn-close-pay');
    if (closeBtn) {
        closeBtn.onclick = () => {
            const prev = state.selectedSeat;
            state.selectedSeat = null;
            state.paymentMessage = null;
            if (prev) updateSeatElement(prev.row, prev.col);
            rerenderPaymentSlot();
        };
    }

    const holderEl = document.getElementById('card-holder');
    const numEl = document.getElementById('card-number');
    const expEl = document.getElementById('card-expiry');
    const cvvEl = document.getElementById('card-cvv');

    if (holderEl) holderEl.oninput = (e) => { state.card.holder = e.target.value; };
    if (numEl) {
        numEl.oninput = (e) => {
            const formatted = formatCardNumber(e.target.value);
            e.target.value = formatted;
            state.card.number = formatted;
        };
    }
    if (expEl) {
        expEl.oninput = (e) => {
            const formatted = formatExpiry(e.target.value);
            e.target.value = formatted;
            state.card.expiry = formatted;
        };
    }
    if (cvvEl) {
        cvvEl.oninput = (e) => {
            const digits = e.target.value.replace(/\D/g, '').slice(0, 4);
            e.target.value = digits;
            state.card.cvv = digits;
        };
    }

    const fillBtn = document.getElementById('btn-fill-fake');
    if (fillBtn) {
        fillBtn.onclick = () => {
            state.card = {
                holder: state.session.username ? state.session.username.toUpperCase() : 'AD SOYAD',
                number: '4543 1111 2222 3333',
                expiry: '12/29',
                cvv: '123',
            };
            rerenderPaymentSlot();
        };
    }

    const payForm = document.getElementById('payment-form');
    if (payForm) {
        payForm.onsubmit = async (e) => {
            e.preventDefault();
            if (!state.currentRoom || !state.selectedSeat || state.paymentBusy) return;

            state.card.holder = holderEl ? holderEl.value : state.card.holder;
            state.card.number = numEl ? numEl.value : state.card.number;
            state.card.expiry = expEl ? expEl.value : state.card.expiry;
            state.card.cvv = cvvEl ? cvvEl.value : state.card.cvv;

            const targetSeat = { row: state.selectedSeat.row, col: state.selectedSeat.col };
            state.paymentBusy = true;
            state.paymentMessage = { type: 'info', text: 'Ödeme servisine bağlanılıyor, lütfen bekleyin...' };
            rerenderPaymentSlot();

            try {
                const res = await BookSeat(
                    state.currentRoom.roomId,
                    targetSeat.row,
                    targetSeat.col,
                    { ...state.card }
                );
                state.paymentBusy = false;

                if (res.status === 'CONFIRMED') {
                    const key = seatKey(targetSeat.row, targetSeat.col);
                    state.bookedSet.add(key);
                    state.mySeatsInRoom.add(key);
                    if (res.ticket) {
                        state.tickets = [res.ticket, ...state.tickets];
                        const navBtn = document.getElementById('btn-nav-tickets');
                        if (navBtn) navBtn.textContent = `Biletlerim (${state.tickets.length})`;
                    }
                    state.selectedSeat = null;
                    state.paymentMessage = { type: 'success', text: res.message };
                    updateSeatElement(targetSeat.row, targetSeat.col);
                    updateSeatStats();
                    rerenderPaymentSlot();
                    return;
                }

                if (res.status === 'ALREADY_BOOKED') {
                    state.bookedSet.add(seatKey(targetSeat.row, targetSeat.col));
                    state.paymentMessage = { type: 'error', text: res.message };
                    updateSeatElement(targetSeat.row, targetSeat.col);
                    updateSeatStats();
                    rerenderPaymentSlot();
                    return;
                }

                if (res.status === 'EXPIRED') {
                    state.roomExpired = true;
                    state.paymentMessage = { type: 'error', text: res.message };
                    render();
                    return;
                }

                state.paymentMessage = { type: 'error', text: res.message };
                rerenderPaymentSlot();
            } catch (err) {
                state.paymentBusy = false;
                state.paymentMessage = { type: 'error', text: errText(err) };
                rerenderPaymentSlot();
            }
        };
    }
}

function bindAdminEvents() {
    const titleEl = document.getElementById('new-room-title');
    const descEl = document.getElementById('new-room-desc');
    const rowsEl = document.getElementById('new-room-rows');
    const colsEl = document.getElementById('new-room-cols');
    const durEl = document.getElementById('new-room-duration');
    const unitEl = document.getElementById('new-room-unit');
    const capEl = document.getElementById('admin-capacity-preview');
    const expEl = document.getElementById('admin-expiry-preview');

    const refreshCapacity = () => {
        if (capEl) capEl.innerHTML = getCapacityText(state.adminDraft.rows, state.adminDraft.cols);
    };
    const refreshExpiry = () => {
        if (expEl) expEl.innerHTML = getExpiryPreviewText(state.adminDraft.durationVal, state.adminDraft.durationUnit);
    };

    if (titleEl) titleEl.oninput = (e) => { state.adminDraft.title = e.target.value; };
    if (descEl) descEl.oninput = (e) => { state.adminDraft.desc = e.target.value; };
    if (rowsEl) rowsEl.oninput = (e) => { state.adminDraft.rows = e.target.value; refreshCapacity(); };
    if (colsEl) colsEl.oninput = (e) => { state.adminDraft.cols = e.target.value; refreshCapacity(); };
    if (durEl) durEl.oninput = (e) => { state.adminDraft.durationVal = e.target.value; refreshExpiry(); };
    if (unitEl) unitEl.onchange = (e) => { state.adminDraft.durationUnit = e.target.value; refreshExpiry(); };

    const resetBtn = document.getElementById('btn-admin-reset');
    if (resetBtn) {
        resetBtn.onclick = () => {
            state.adminDraft = defaultAdminDraft();
            state.adminMessage = null;
            render();
        };
    }

    const createForm = document.getElementById('create-room-form');
    if (createForm) {
        createForm.onsubmit = async (e) => {
            e.preventDefault();
            if (state.adminBusy) return;

            const title = (titleEl ? titleEl.value : state.adminDraft.title).trim();
            const desc = (descEl ? descEl.value : state.adminDraft.desc).trim();
            const rows = Number(rowsEl ? rowsEl.value : state.adminDraft.rows);
            const cols = Number(colsEl ? colsEl.value : state.adminDraft.cols);
            const durationVal = Number(durEl ? durEl.value : state.adminDraft.durationVal);
            const durationUnit = unitEl ? unitEl.value : state.adminDraft.durationUnit;
            const durationMs = durationToMs(durationVal, durationUnit);

            state.adminDraft = { title, desc, rows, cols, durationVal, durationUnit };

            if (!title) {
                state.adminMessage = { type: 'error', text: 'Etkinlik başlığı boş bırakılamaz.' };
                render();
                return;
            }
            if (!Number.isInteger(rows) || !Number.isInteger(cols) || rows < 1 || rows > 200 || cols < 1 || cols > 200) {
                state.adminMessage = { type: 'error', text: 'Sıra ve sütun sayısı 1 ile 200 arasında tam sayı olmalıdır.' };
                render();
                return;
            }
            const maxMs = 365 * 24 * 60 * 60 * 1000;
            if (!Number.isInteger(durationVal) || durationMs < 1000 || durationMs > maxMs) {
                state.adminMessage = { type: 'error', text: 'Satış süresi 1 saniye ile 365 gün arasında tam sayı olmalıdır.' };
                render();
                return;
            }

            state.adminBusy = true;
            state.adminMessage = { type: 'info', text: 'Etkinlik oluşturuluyor...' };
            render();

            try {
                const roomId = await CreateRoom({
                    roomTitle: title,
                    roomDescription: desc,
                    rowCount: rows,
                    colCount: cols,
                    durationMs,
                });
                const expiresAtMs = Date.now() + durationMs;
                state.adminBusy = false;
                state.createdHistory = [
                    { title, rows, cols, expiresAtMs, roomId },
                    ...state.createdHistory,
                ];
                state.adminDraft = {
                    ...defaultAdminDraft(),
                    rows,
                    cols,
                    durationVal,
                    durationUnit,
                };
                state.adminMessage = {
                    type: 'success',
                    html: true,
                    text: `"${escapeHtml(title)}" etkinliği oluşturuldu (${rows}&times;${cols}, kapanış: ${formatUnixMs(expiresAtMs)}).<br/>Oda ID: <span class="mono-id">${escapeHtml(roomId)}</span>`,
                };
            } catch (err) {
                state.adminBusy = false;
                state.adminMessage = { type: 'error', text: errText(err) };
            }
            render();
        };
    }
}

function bindViewEvents() {
    const logoutBtn = document.getElementById('btn-logout');
    if (logoutBtn) {
        logoutBtn.onclick = async () => {
            await Logout();
            state.session = { loggedIn: false, userId: 0, username: '', isAdmin: false, expiresAt: 0 };
            state.currentRoom = null;
            state.tickets = [];
            state.selectedSeat = null;
            state.paymentMessage = null;
            state.authMessage = null;
            state.eventsMessage = null;
            state.adminMessage = null;
            state.adminBusy = false;
            state.adminDraft = defaultAdminDraft();
            state.createdHistory = [];
            state.view = 'auth';
            render();
        };
    }

    const navTicketsBtn = document.getElementById('btn-nav-tickets');
    if (navTicketsBtn) {
        navTicketsBtn.onclick = async () => {
            if (state.view === 'room') {
                await backToEvents();
            }
            state.highlightTickets = true;
            render();
            setTimeout(() => {
                state.highlightTickets = false;
                const el = document.getElementById('tickets-panel');
                if (el) el.classList.remove('flash');
            }, 900);
        };
    }

    const crumbHome = document.getElementById('crumb-home');
    if (crumbHome) crumbHome.onclick = () => backToEvents();
    const crumbEvents = document.getElementById('crumb-events');
    if (crumbEvents) crumbEvents.onclick = () => backToEvents();

    if (state.view === 'auth') {
        const tabLogin = document.getElementById('tab-login');
        const tabRegister = document.getElementById('tab-register');
        if (tabLogin) tabLogin.onclick = () => { state.authMode = 'login'; state.authMessage = null; render(); };
        if (tabRegister) tabRegister.onclick = () => { state.authMode = 'register'; state.authMessage = null; render(); };

        const authForm = document.getElementById('auth-form');
        if (authForm) {
            authForm.onsubmit = async (e) => {
                e.preventDefault();
                const username = document.getElementById('auth-username').value.trim();
                const password = document.getElementById('auth-password').value;
                const submitBtn = document.getElementById('btn-auth-submit');
                submitBtn.disabled = true;
                state.authMessage = null;

                try {
                    const session = state.authMode === 'login'
                        ? await Login(username, password)
                        : await Register(username, password);
                    state.session = session;
                    if (session.isAdmin) {
                        state.adminMessage = null;
                        state.adminDraft = defaultAdminDraft();
                        state.createdHistory = [];
                        state.view = 'admin';
                        render();
                        return;
                    }
                    state.view = 'events';
                    state.eventsMessage = null;
                    await refreshEventsAndTickets();
                } catch (err) {
                    state.authMessage = { type: 'error', text: errText(err) };
                    render();
                }
            };
        }
    }

    if (state.view === 'admin') {
        bindAdminEvents();
    }

    if (state.view === 'events') {
        const refreshBtn = document.getElementById('btn-refresh-rooms');
        if (refreshBtn) refreshBtn.onclick = () => refreshEventsAndTickets();

        document.querySelectorAll('[data-enter-room]').forEach((btn) => {
            btn.onclick = (e) => {
                e.stopPropagation();
                enterRoom(btn.getAttribute('data-enter-room'));
            };
        });

        document.querySelectorAll('.event-row').forEach((row) => {
            row.onclick = () => {
                const roomId = row.getAttribute('data-room-id');
                if (roomId) enterRoom(roomId);
            };
        });
    }

    if (state.view === 'room') {
        const backBtn = document.getElementById('btn-back-events');
        if (backBtn) backBtn.onclick = () => backToEvents();

        const seatScroll = document.getElementById('seat-scroll');
        if (seatScroll) {
            seatScroll.onclick = (e) => {
                const btn = e.target.closest('.seat-btn');
                if (!btn || btn.disabled || state.paymentBusy || state.roomExpired) return;
                const row = Number(btn.getAttribute('data-row'));
                const col = Number(btn.getAttribute('data-col'));
                if (state.bookedSet.has(seatKey(row, col))) return;

                const prev = state.selectedSeat;
                state.selectedSeat = { row, col };
                state.paymentMessage = null;
                if (prev) updateSeatElement(prev.row, prev.col);
                updateSeatElement(row, col);
                rerenderPaymentSlot();
            };
        }

        bindPaymentEvents();
    }
}

async function refreshEventsAndTickets() {
    if (state.session.isAdmin) return;
    state.roomsLoading = true;
    state.eventsMessage = null;
    render();
    try {
        const [rooms, tickets] = await Promise.all([ListRooms(), GetMyTickets()]);
        state.rooms = rooms || [];
        state.tickets = tickets || [];
    } catch (err) {
        state.eventsMessage = { type: 'error', text: errText(err) };
    } finally {
        state.roomsLoading = false;
        render();
    }
}

async function enterRoom(roomId) {
    if (state.session.isAdmin) return;
    state.joiningRoomId = roomId;
    state.pendingSeatUpdates = [];
    state.eventsMessage = null;

    try {
        const details = await JoinEvent(roomId);
        state.currentRoom = details;
        state.currentStreamGen = details.streamGen;
        state.bookedSet = new Set((details.bookedSeats || []).map((s) => seatKey(s.row, s.col)));
        for (const pending of state.pendingSeatUpdates) {
            if (pending.roomId === roomId && pending.gen === details.streamGen) {
                for (const s of pending.seats) {
                    state.bookedSet.add(seatKey(s.row, s.col));
                }
            }
        }
        state.pendingSeatUpdates = [];
        state.joiningRoomId = null;
        state.selectedSeat = null;
        state.paymentBusy = false;
        state.paymentMessage = null;
        state.streamLive = true;
        state.streamNotice = null;
        state.roomExpired = details.expiresAtMs <= Date.now();
        syncMySeatsForCurrentRoom();
        state.view = 'room';
        render();
    } catch (err) {
        state.joiningRoomId = null;
        state.pendingSeatUpdates = [];
        state.eventsMessage = { type: 'error', text: errText(err) };
        render();
    }
}

async function backToEvents() {
    if (state.session.isAdmin || state.view === 'events') return;
    await LeaveCurrentRoom();
    state.currentRoom = null;
    state.currentStreamGen = 0;
    state.bookedSet = new Set();
    state.selectedSeat = null;
    state.paymentBusy = false;
    state.paymentMessage = null;
    state.streamLive = false;
    state.streamNotice = null;
    state.view = 'events';
    await refreshEventsAndTickets();
}

function registerRuntimeEvents() {
    EventsOff('seat:update');
    EventsOff('stream:closed');

    EventsOn('seat:update', (ev) => {
        if (state.session.isAdmin || !ev || !Array.isArray(ev.seats)) return;

        if (state.joiningRoomId && ev.roomId === state.joiningRoomId) {
            state.pendingSeatUpdates.push(ev);
            return;
        }
        if (
            state.view !== 'room' ||
            !state.currentRoom ||
            ev.roomId !== state.currentRoom.roomId ||
            ev.gen !== state.currentStreamGen
        ) {
            return;
        }

        let selectedJustTaken = false;
        for (const s of ev.seats) {
            const key = seatKey(s.row, s.col);
            if (state.bookedSet.has(key)) continue;
            state.bookedSet.add(key);
            updateSeatElement(s.row, s.col);
            if (
                state.selectedSeat &&
                !state.paymentBusy &&
                state.selectedSeat.row === s.row &&
                state.selectedSeat.col === s.col
            ) {
                selectedJustTaken = true;
            }
        }
        updateSeatStats();

        if (selectedJustTaken) {
            state.paymentMessage = {
                type: 'error',
                text: 'Bu koltuk az önce başka bir kullanıcı tarafından kapıldı. Lütfen başka bir yeşil koltuk seçin.',
            };
            rerenderPaymentSlot();
        }
    });

    EventsOn('stream:closed', (ev) => {
        if (
            state.session.isAdmin ||
            !ev ||
            state.view !== 'room' ||
            !state.currentRoom ||
            ev.roomId !== state.currentRoom.roomId ||
            ev.gen !== state.currentStreamGen
        ) {
            return;
        }
        state.streamLive = false;
        state.streamNotice = ev.reason || 'Canlı bağlantı kapandı.';
        render();
    });
}

function startTickTimer() {
    if (tickTimer) clearInterval(tickTimer);
    tickTimer = setInterval(() => {
        if (state.view === 'admin') {
            const expEl = document.getElementById('admin-expiry-preview');
            if (expEl) {
                expEl.innerHTML = getExpiryPreviewText(state.adminDraft.durationVal, state.adminDraft.durationUnit);
            }
        } else if (state.view === 'events') {
            document.querySelectorAll('[data-expiry]').forEach((el) => {
                const rem = formatRemaining(el.getAttribute('data-expiry'));
                el.textContent = rem.text;
                el.classList.toggle('urgent', rem.urgent);
            });
        } else if (state.view === 'room' && state.currentRoom) {
            const cd = document.getElementById('room-countdown');
            const rem = formatRemaining(state.currentRoom.expiresAtMs);
            if (cd) {
                cd.textContent = rem.text;
                cd.classList.toggle('expired', rem.expired);
            }
            if (rem.expired && !state.roomExpired) {
                state.roomExpired = true;
                state.paymentMessage = { type: 'error', text: 'Etkinliğin rezervasyon süresi doldu.' };
                render();
            }
        }
    }, 1000);
}

async function init() {
    registerRuntimeEvents();
    startTickTimer();
    try {
        state.session = await GetSession();
        if (state.session.loggedIn) {
            if (state.session.isAdmin) {
                state.view = 'admin';
                render();
                return;
            }
            state.view = 'events';
            await refreshEventsAndTickets();
            return;
        }
    } catch (err) {
        state.authMessage = { type: 'error', text: errText(err) };
    }
    render();
}

init();
