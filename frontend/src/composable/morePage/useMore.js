import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useMore() {
    const moreData = ref(null);
    const loading = ref(false);
    const error = ref(null);

    const fetchMore = async () => {
        loading.value = true;
        try {
            const response = await api.get("/more");
            moreData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchMore();
    });

    return { moreData, loading, error };
}
