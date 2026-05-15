import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function useUnansweredPost() {
    const unansweredPostData = ref(null);
    const loading = ref(false);
    const error = ref(null);

    const fetchUnansweredPost = async () => {
        loading.value = true;
        try {
            const response = await api.get("/unanswered");
            unansweredPostData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchUnansweredPost();
    });

    return { unansweredPostData, loading, error };
}
