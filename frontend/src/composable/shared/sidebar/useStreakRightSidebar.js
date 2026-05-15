
import { onMounted, ref} from "vue";
import api from "@/api/axios";


export function useStreakRigthsidebar() {
    const streakData = ref([]);
    const loading = ref(false)
    const error = ref(null)

    const fectchStreak = async() => {
        loading.value = true;
        try {
            const response = await api.get('/getStreakRightSidebar');
            streakData.value = response.data;
        } catch (err) {
            error.value = err.message;
        } finally {
            loading.value = false
        }
    }; 
    onMounted(() => {
        fectchStreak();
    })
    return {streakData, loading,error}
 }