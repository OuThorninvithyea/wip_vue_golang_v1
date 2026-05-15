import { onMounted, ref } from 'vue';
import api from '@/api/axios';

export function useDiscussionPosts() {
    const discussionPostsData = ref(null);
    const loading = ref(false);
    const error = ref(null);

    const fetchDiscussionPosts = async () => {
        loading.value = true;
        try {
            const response = await api.get('/getDiscussionPosts');
            discussionPostsData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false;
        }
    };

    onMounted(() => {
        fetchDiscussionPosts();
    });

    return { discussionPostsData, loading, error };
}
