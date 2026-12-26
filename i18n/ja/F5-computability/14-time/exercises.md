---
title: 演習
---

::: exercise exr:pnp-successor {level=1}
長さ $n \ge 1$ の $2^n$ ワードにわたる Succ の平均ステップ数を求め、それを $t_{\mathrm{Succ}}(n)$ と比較します。
:::

::: exercise exr:pnp-polynomial {level=1}
$t_1 = O(t_2)$ のときに $\mathrm{TIME}(t_1) \subseteq \mathrm{TIME}(t_2)$ であること、および P が和集合、交差、および補数の下で閉じていることを示します。
:::

::: exercise exr:pnp-bh {level=1}
$\langle \mathrm{Pal} \rangle \# 0110 \# 1^{10}$は$\mathrm{BH}$にありますか？ $1^{10}$ の代わりに $1^{16}$ が入った $\mathrm{BH}$ にありますか?
:::

::: exercise exr:pnp-pal-two-tapes {level=2}
@sec:turm-variants の Pal2 として機能する 2 つのテープを備えたマシンのテーブルを作成し、長さ $n$ のすべてのワードで $3n + 4$ ステップを取ることを示します。
:::

::: exercise exr:pnp-simulation {level=2}
$t = 3n + 4$ および $k = 2$ を使用して、$0^{64}$ 上の Pal2 のバインドされた @eq:turm-square-bound を評価し、シミュレーションの $26\,467$ ステップと比較します。
:::

::: exercise exr:pnp-np-sigma {level=2}
NP が和集合と交差で閉じていること、および $A \le_p B$ と $B \in \mathrm{NP}$ のときに $A \in \mathrm{NP}$ であることを示します。
:::

::: exercise exr:pnp-two-step {level=2}
$u = 1$、$m = 0$、$T = 2$のパリティのタブローの節を@eq:pnp-tableau-countで数えます。式は満たされますか?
:::

::: exercise exr:pnp-unit-add {level=2}
$P$ を、バイナリ長 $n$ の入力で単位コスト $U$ で実行する、$\mathrm{mul}$ のないレジスタ プログラムとする。その対数コストが最大 $U(1 + 3(n + U))$ であることを示します。
:::

::: exercise exr:pnp-bh-exp {level=2}
$\mathrm{BH}_2$ が時間 $2^{O(m)}$ で決定されることを示します。ここで、$m$ は入力の長さです。
:::

::: exercise exr:pnp-multitape-general {level=2}
@thm:turm-multitape の 1 テープ マシンは、$1 \le n \le t$ の場合、クLeanアップまでに最大 $(4k + 23) t^2$ ステップかかることを示します。 $t < n$の場合はどうなりますか?
:::

::: exercise exr:pnp-register-div {level=3}
$R_k > 0$ に $R_i = \lfloor R_j / R_k \rfloor$ を設定する命令 $\mathrm{div}(i, j, k)$ を追加します。 @thm:pnp-register-cost のパート 1 を教科書部門で拡張します。
:::

::: exercise exr:pnp-two-way-tableau {level=3}
セル $-T, \dots, T$ を使用して、双方向テープを使用してマシンの境界付きタブローを直接書き込みます。条項は何条ありますか?
:::

::: exercise exr:pnp-conp {level=3}
一部の NP 完全セットが coNP にある場合は、$\mathrm{NP} = \mathrm{coNP}$ を表示します。
:::

::: exercise exr:pnp-bh-np-complete {level=3}
$\mathrm{BH}_N$ を単語 $\langle M \rangle \# x \# 1^t$ のセットとし、$M$ が $|y| = t$ を含むいくつかの $y$ の $t$ ステップ内の $x \# y$ で停止するようにします。 $\mathrm{BH}_N$ が NP 完全であることを示します。
:::

::: exercise exr:pnp-cook1971 {level=4 source=cook1971}
クック氏は、coNP が命名される前に、選言正規形でトートロジーを認識することは充足可能性と同じくらい難しいことを示しました。 @thm:ckl-cook-levin から、これらのトートロジーが coNP 完全セットを形成することを証明してください。
:::

::: exercise exr:pnp-baker1975 {level=4 source=baker1975}
@sec:pnp-relativizeで$B$の構築を実行します。マシンがどの単語をクエリするかを正確に調べて、$L_B \notin \mathrm{P}^B$ を示します。
:::

::: exercise exr:pnp-compute {level=2 compute=true}
Go パッケージ `examples/F5/time` を使用します。

1. $T = 5$ で長さ $4$ の各ワードのパリティのタブローを構築し、それを解きます。満足できるものはいくつありますか？
2. $T = 5, \dots, 10$ の $m = 4$ 空きセルを持つパリティの句の数を出力し、@eq:pnp-tableau-count と比較します。 $N / (T + 1)^2$ はどのような傾向がありますか?
:::

::: exercise exr:pnp-lean {level=2 lean=true}
Mathlib で、`Bool` の恒等式が `Turing.idComputableInPolyTime` を使用して多項式時間で計算可能であること、およびその時間限界が定数多項式 $1$ であることを示します。
:::

::: lean exr:pnp-lean
:::
