import { createRouter, createWebHistory } from "vue-router";
import InventoryView from "./views/InventoryView.vue";
import LocationsView from "./views/LocationsView.vue";
import DecksView from "./views/DecksView.vue";
import DeckView from "./views/DeckView.vue";
import WantView from "./views/WantView.vue";
import WishListsView from "./views/WishListsView.vue";
import WishListView from "./views/WishListView.vue";

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", component: InventoryView },
    { path: "/locations", component: LocationsView },
    { path: "/decks", component: DecksView },
    { path: "/decks/:id", component: DeckView },
    { path: "/want", component: WantView },
    { path: "/wishlists", component: WishListsView },
    { path: "/wishlists/:id", component: WishListView },
  ],
});
