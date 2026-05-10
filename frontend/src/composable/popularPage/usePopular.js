import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function usePopularPost() {
    const popularPostData = ref(null);
    const loading = ref(false);
    const error = ref(null);

    const fetchPopularPost = async () => {
        loading.value = true;
        try {
            const response = await api.get("/popular");
            popularPostData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchPopularPost();
    });

    return { popularPostData, loading, error };
}
