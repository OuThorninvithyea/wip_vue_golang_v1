import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useSearch() {
    const searchData = ref(null);
    const loading = ref(false);
    const error = ref(null);

    const fetchSearch = async () => {
        loading.value = true;
        try {
            const response = await api.get("/search");
            searchData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchSearch();
    });

    return { searchData, loading, error };
}
