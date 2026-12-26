---
title: 概要
---

- 健全性: $\Gamma \vdash \varphi$ の場合は、$\Gamma \models \varphi$ (@thm:psc-soundness)。証明は、開いた仮定に関する主張を伴う導出の帰納です。カウンターモデル、つまり $\varphi$ ではなく $\Gamma$ を満たす割り当ては、$\Gamma \nvdash \varphi$ を証明し、@alg:psc-countermodel は DPLL を使用してそれを検索します。
- $a \leq b$ の $a \to b = 1$ を含む 3 つの値のテーブルは、RAA を除く各ルールを通じて値 $1$ を保持します。したがって、$p \vee \neg p$、$\neg \neg p \to p$、およびパースの法則は、直観主義的論理 (@prop:psc-peirce-not-intuitionistic) では導出できません。
- $\Gamma$ は、$\Gamma \nvdash \bot$ (@def:psc-consistent) の場合に一致します。 $\Gamma \cup \{\neg \varphi\}$ が一貫しており、各有限サブセットが (@prop:psc-consistent-iff) である場合にセットが一貫している場合に限り、$\Gamma \nvdash \varphi$。完全性は、各一貫性のあるセットが満足可能である (@prop:psc-completeness-form) と同等です。
- 最大一貫セットには、$\varphi$ ごとに $\varphi$ または $\neg \varphi$ が含まれており、$\neg$、$\wedge$、$\vee$、および $\to$ (@prop:psc-maximal-properties) の真理値表に従います。リンデンバウムの補題は、すべての式のリスト (@thm:psc-lindenbaum) を通じて、各一貫したセットを最大の一貫したセットに拡大します。
- $p \in \Gamma^*$ に対する代入 $v(p) = 1$ は、$\Gamma^*$ の式を正確に真 (@lem:psc-truth-lemma) にします。したがって、それぞれの整合性のあるセットは満足可能であり、$\Gamma \models \varphi$ は $\Gamma \vdash \varphi$ (@thm:psc-completeness、@cor:psc-strong-completeness) を意味します。
- 有限の $\Gamma$ の場合、真理値表は $\Gamma \vdash \varphi$ (@cor:psc-decidable) かどうかを決定します。
- コンパクト性: 一連の式は、各有限部分集合が (@thm:psc-compactness) である場合に満たされます。それは導出の完全性と有限性から生じます。次数の拡張など、条件が無限にある問題は、解くことができる有限部分を含む一連の式になります。
- ケーニッヒの補題: バイナリ文字列の無限ツリーには無限のパス (@thm:psc-konig) があります。部分割り当てのツリーは、コンパクトさの 2 番目の証明 (@thm:psc-compactness-konig) を提供します。これにより、無限マップは 4 色のカラーリングを持ち、各有限の正方形 (@prop:psc-tiling) をタイル化するときに、タイルのセットが平面をタイル化します。
- ゾーンの補題では、リンデンバウムの補題と完全性が変数の任意のセット (@sec:psc-zorn) に当てはまります。
