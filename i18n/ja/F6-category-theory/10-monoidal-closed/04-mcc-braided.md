---
title: 編み込みと対称性
---

このセクションでは、自然同型写像 $A \otimes B \to B \otimes A$ をモノイド カテゴリに追加します。同型写像は 2 つの六角形を満たさなければなりません。段階的なベクトル空間には 2 番目の編組があり、編組グループは正方形がアイデンティティではない編組を与えます。

## 定義

::: definition def:mcc-braided (編組および対称モノイド カテゴリ)
**編組モノイダル圏**は、自然同型 $\sigma_{A, B} \colon A \otimes B \to B \otimes A$、**編組**を持つモノイダル圏 $\mathcal{C}$ であり、すべてのオブジェクト $A$、$B$、および $C$ について 2 つの六角形が交換されます。
$$ \alpha_{B, C, A} \circ \sigma_{A, B \otimes C} \circ \alpha_{A, B, C} = (1_B \otimes \sigma_{A, C}) \circ \alpha_{B, A, C} \circ (\sigma_{A, B} \otimes 1_C) , $$ {#eq:mcc-hexagon}
$$ \alpha^{-1}_{C, A, B} \circ \sigma_{A \otimes B, C} \circ \alpha^{-1}_{A, B, C} = (\sigma_{A, C} \otimes 1_B) \circ \alpha^{-1}_{A, C, B} \circ (1_A \otimes \sigma_{B, C}) . $$
さらに、すべての $A$ および $B$ に対して $\sigma_{B, A} \circ \sigma_{A, B} = 1_{A \otimes B}$ の場合、これは **対称モノイド カテゴリ **です。
:::

::: lean def:mcc-braided
:::

最初の六角形は、$A$ を右に移動する 2 つの方法、つまり $B \otimes C$ を 1 ステップで通過するか、$B$ を通過してから $C$ (@fig:mcc-hexagon) を通過するかを比較しています。 2 番目は、左に移動する $C$ に対して同じことを行います。対称モノイド カテゴリでは、$\sigma_{A, B}$ は $\sigma_{B, A}$ の逆であるため、2 番目の六角形が最初の六角形の後に続きます。コヒーレンス定理が許すようにアソシエーターを抑制すると、六角形は次のようになります。
$$ \sigma_{A, B \otimes C} = (1_B \otimes \sigma_{A, C}) \circ (\sigma_{A, B} \otimes 1_C) , \qquad \sigma_{A \otimes B, C} = (\sigma_{A, C} \otimes 1_B) \circ (1_A \otimes \sigma_{B, C}) . $$

4 つの例が続きます。

1. *製品。* 有限積を含むカテゴリでは、スワップ $\sigma = \langle \pi_2, \pi_1 \rangle \colon A \times B \to B \times A$ は対称です。 @eq:mcc-hexagon の両辺は射 $(A \times B) \times C \to B \times (C \times A)$ であり、その成分は $B$、$C$、$A$ への射影であるため等しく、$\sigma \circ \sigma$ は恒等の成分を持ちます。したがって、$\mathsf{Set}$、$\mathsf{Top}$、および $\mathsf{Cat}$ は対称モノイドです。
2. *ベクトル空間* $(\mathsf{Vect}_K, \otimes, K)$ では、純粋なテンソルのチェックにより、スワップ $v \otimes w \mapsto w \otimes v$ は対称です。
3. *可換モノイド。* モノイド $M$ の離散モノイダル圏では、編組は単位 $1_{m n} \colon m n \to n m$ です。つまり、$M$ が可換である場合に正確に存在し、その場合は対称になります。
4. *段階的なベクトル空間。* 以下の @prop:mcc-graded-symmetric の符号規則は、スワップではない対称性を与えます。

$F \circ G$ と $G \circ F$ は同型 (@sec:mcc-opening) である必要がないため、$\mathsf{Set}$ のエンド関手にはブレイディングがありません。

::: figure fig:mcc-hexagon {fig=f6-mcc-hexagon width=0.95}
編組の最初の六角形と、段階的なベクトル空間上の記号の規則。左: $(A \otimes B) \otimes C$ から $B \otimes (C \otimes A)$ への 2 つのパス ($A \otimes B$ の場合は $A B$ と書かれます) は等しいです。上のパスは 1 ステップで $A$ から $B \otimes C$ を通過し、下のパスは $A$ から $B$ を通過し、次に $C$ を通過します。右: $|a|$、$|b|$、および $|c|$ の同次ベクトル $a$、$b$、および $c$ の場合、上のパスは $a \otimes b \otimes c$ に $(-1)^{|a| (|b| + |c|)}$ を乗算し、下のパスは $(-1)^{|a| |b|} (-1)^{|a| |c|}$ を乗算します。この表には、8 つの度の選択肢の両方の符号がリストされています。プログラムは、最大 $2$ 次元の段階空間のすべてのトリプル上の符号付き置換行列として、六角形と $\sigma \circ \sigma = 1$ の両方をチェックします。
:::

## Graded vector spaces

段階的ベクトル空間は、分解 $V = V_0 \oplus V_1$ を持つベクトル空間 $V$ です。 $V_0$ のベクトルは偶数で、$V_1$ のベクトルは奇数です。 $V_0$ または $V_1$ のベクトルは同次であり、その次数 $|v|$ は $0$ または $1$ です。段階的空間の射は、$f(V_0) \subseteq W_0$ および $f(V_1) \subseteq W_1$ を含む線形マップ $f$ です。テンソル積 $V \otimes W$ は次のようにグレーディングされます。
$$ (V \otimes W)_0 = (V_0 \otimes W_0) \oplus (V_1 \otimes W_1) , \qquad (V \otimes W)_1 = (V_0 \otimes W_1) \oplus (V_1 \otimes W_0) , $$
したがって、$|v \otimes w| = |v| + |w|$ モジュロ $2$ となります。フィールド $K$ は $K_1 = 0$ でグレーディングされます。 $\mathsf{Vect}_K$ のアソシエーターとユニターは次数を保持するため、段階的なベクトル空間はモノイド カテゴリを形成します。

::: proposition prop:mcc-graded-symmetric (The sign rule) {lean="none: this library has not stated the hexagon identities yet"}
$K$ をフィールドとします。 $K$ 上の段階的なベクトル空間では、線形マップは次のようになります。
$$ \sigma_{V, W}(v \otimes w) = (-1)^{|v| |w|} \, w \otimes v $$
同種の場合、$v$ と $w$ は対称を形成します。 $K$ の特性が $2$ ではない場合、この対称性はスワップではありません。
:::

::: proof
$V_i \otimes W_j$ では、マップ $\sigma$ は $(-1)^{i j}$ 倍のスワップであるため、線形で次数が維持され、同型写像になります。これらのベクトルが $0$ ではない場合の射 $f$ および $g$、$\sigma((f \otimes g)(v \otimes w)) = (-1)^{|f(v)| |g(w)|} g(w) \otimes f(v)$、$|f(v)| = |v|$ および $|g(w)| = |w|$ の場合。したがって、$\sigma$ は自然です。 @eq:mcc-hexagon では、アソシエーターは同じ係数を持つ純粋なテンソルを純粋なテンソルに送信します。同次因子の $(a \otimes b) \otimes c$ では、$|b \otimes c| = |b| + |c|$ なので、左側は符号 $(-1)^{|a| (|b| + |c|)}$ になります。右側は、同じ符号の $(-1)^{|a| |b|} (-1)^{|a| |c|}$ を与えます。 2 番目の六角形も同様に両側に $(-1)^{(|a| + |b|) |c|}$ を与えます。最後に、$\sigma \circ \sigma$ は $v \otimes w$ と $(-1)^{2 |v| |w|} = 1$ を乗算します。奇数ベクトル $v \ne 0$、$\sigma(v \otimes v) = -v \otimes v$ の場合、$K$ の $2 \ne 0$ の場合、$v \otimes v$ ではありません。
:::

段階空間から $\mathsf{Vect}_K$ への忘却関手は強力なモノイドであり、$\varphi$ および $\varphi_0$ としてのアイデンティティを持ちます。符号ルールはスワップに送信されません。スワップは段階空間の対称性でもあるため、1 つのモノイド カテゴリには 2 つの異なる対称性があります。

## マトリックスとしての編組

パッケージ `monoidal` は、基底ベクトルの次数のリストによって段階的空間を保存します。関数 `Braid` は、$\sigma_{U, V}$ の行列を構築します。両方のベクトルが奇数の場合、$i n + k$ の代わりに $e_i \otimes f_k$ を、符号 $-1$ を付けて $k m + i$ の代わりに $\pm f_k \otimes e_i$ に送信します。

```go file=examples/F6/monoidal/monoidal.go region=swap
m, n := u.Dim(), v.Dim()
perm := make([]int, m*n)
sign := make([]int64, m*n)
for i := 0; i < m; i++ {
    for k := 0; k < n; k++ {
        perm[i*n+k] = k*m + i // e_i ⊗ f_k goes to f_k ⊗ e_i
        sign[i*n+k] = 1
        if u[i] == 1 && v[k] == 1 { // two odd vectors pass each other
            sign[i*n+k] = -1
        }
    }
}
```

アソシエーターは恒等行列であるため、関数 `Hexagons` は、最大 $2$ 次元の段階空間のすべてのトリプルについて、上の六角形の 2 つの短い形式を @alg:mcc-kronecker でチェックします。

## 三つ編み

編み込みは対称である必要はありません。 $n$ ストランドでは、ブレード グループ $B_n$ にはジェネレーター $s_1, \dots, s_{n - 1}$ があり、$s_i$ はストランド $i + 1$ を介してストランド $i$ と交差し、$|i - j| \ge 2$ のリレーション $s_i s_{i + 1} s_i = s_{i + 1} s_i s_{i + 1}$ および $s_i s_j = s_j s_i$ があります。三つ編みは、オブジェクトとして自然数、射 $n \to n$ として群 $B_n$ を持ち、異なる数の間に射は存在しない、厳密な三つ編みモノイド カテゴリを形成します。商品は三つ編みを2つ並べて、$\sigma_{1, 1} = s_1$となります。 $B_2$ は無限循環であるため、ここで $s_1 \circ s_1$ は恒等式ではありません。どの編組モノイド カテゴリでも、$B_n$ は $n$ 因子を使用して $A \otimes \cdots \otimes A$ に作用し、対称のものでは、対称グループ $S_n$ を介してアクション因子を作用します。

::: check chk:mcc-braided
1. 要素 $((a, b), c)$ の $(\mathsf{Set}, \times, 1)$ の最初の六角形を確認します。
2. 傾斜空間では、$u$ を偶数、$v$ と $w$ を奇数とします。 $\sigma(u \otimes v)$、$\sigma(v \otimes w)$、および $\sigma(v \otimes (u \otimes w))$ を計算します。
3. $(\mathsf{Set}, \times, 1)$ では、$\sigma_{1, A} = \rho_A^{-1} \circ \lambda_A$ を示します。
:::
