import { onMounted, ref } from "vue";
import api from "@/api/axios";

export function Posts(){
    const postsData = ref([]);
    const loading = ref(false);
    const error = ref(null);

    const fecthPosts = async() => {
        loading.value = true;
        try {
            const response =  await api.get("/getPosts");
            postsData.value = response.data
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }

    };

    onMounted(() => {
        fecthPosts();
    })
    return {postsData, loading, error}
} 